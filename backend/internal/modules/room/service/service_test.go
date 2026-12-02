package service_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	roompg "rental-management/backend/internal/modules/room/adapter/postgres"
	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/modules/room/service"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	userentity "rental-management/backend/internal/modules/user/entity"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
	workspaceservice "rental-management/backend/internal/modules/workspace/service"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/database"
	"rental-management/backend/internal/platform/dbtest"
	"rental-management/backend/internal/platform/storage"
)

// setup returns the service and two workspaces, to check neither can reach the other's rooms.
func setup(t *testing.T) (*service.Service, uuid.UUID, uuid.UUID) {
	svc, a, b, _ := setupWithFiles(t)
	return svc, a, b
}

// memory stands in for the bucket: files by key, with uploads put in directly.
type memory struct{ files map[string]memoryFile }

type memoryFile struct {
	body    []byte
	version int
}

func (m *memory) PresignPut(_ context.Context, key, contentType string, _ int64, _ time.Duration) (storage.Upload, error) {
	return storage.Upload{URL: key, Headers: map[string]string{"Content-Type": contentType}}, nil
}

// put sends bytes to an upload URL, as the browser does.
func (m *memory) put(url string, body []byte) {
	m.files[url] = memoryFile{body: body, version: m.files[url].version + 1}
}

func (m *memory) Stat(_ context.Context, key string) (storage.Object, error) {
	f, ok := m.files[key]
	if !ok {
		return storage.Object{}, storage.ErrNotFound
	}
	return storage.Object{Size: int64(len(f.body)), Version: strconv.Itoa(f.version)}, nil
}

func (m *memory) ReadStart(_ context.Context, key string, n int) ([]byte, error) {
	f, ok := m.files[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return f.body[:min(n, len(f.body))], nil
}

func (m *memory) Publish(ctx context.Context, from, to, _, version string) error {
	obj, err := m.Stat(ctx, from)
	if err != nil {
		return err
	}
	if obj.Version != version {
		return storage.ErrChanged
	}
	m.put(to, m.files[from].body)
	return nil
}

func (m *memory) Delete(_ context.Context, key string) error {
	delete(m.files, key)
	return nil
}

func (m *memory) URL(key string) string { return "https://files.test/" + key }

// setupWithFiles also returns the stored photos.
func setupWithFiles(t *testing.T) (*service.Service, uuid.UUID, uuid.UUID, *memory) {
	t.Helper()
	ctx := context.Background()
	db := dbtest.New(t)
	users := userpg.NewRepository(db)
	workspaces := workspaceservice.New(workspacepg.NewRepository(db), users, database.NewTxManager(db), time.Hour)
	u, err := users.UpsertByGoogleSub(ctx, &userentity.User{GoogleSub: "sub|owner", Email: "owner@example.com", Name: "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := workspaces.CreateWorkspace(ctx, u, "A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := workspaces.CreateWorkspace(ctx, u, "B")
	if err != nil {
		t.Fatal(err)
	}
	files := &memory{files: map[string]memoryFile{}}
	return service.New(roompg.NewRepository(db), files, database.NewTxManager(db)), a.WorkspaceID, b.WorkspaceID, files
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	if err == nil || apperr.KindOf(err) != kind {
		t.Fatalf("want %s error, got %v", kind, err)
	}
}

func room(property, number string) entity.Details {
	return entity.Details{PropertyName: property, Number: number, Type: "studio", Status: entity.StatusAvailable}
}

func ptr[T any](v T) *T { return &v }

func TestRooms(t *testing.T) {
	svc, ws, _ := setup(t)
	ctx := context.Background()

	d := room("Ideo", "1203")
	d.Building, d.Rent, d.Deposit, d.SizeSqm = "A", ptr[int64](1_500_000), ptr[int64](3_000_000), ptr(28.5)
	d.Facilities, d.Amenities = []entity.Facility{"pool"}, []entity.Amenity{"microwave"}
	r, err := svc.CreateRoom(ctx, ws, d)
	if err != nil {
		t.Fatal(err)
	}
	if *r.Rent != 1_500_000 || *r.SizeSqm != 28.5 || r.Facilities[0] != "pool" || r.Amenities[0] != "microwave" {
		t.Errorf("room not stored as given: %+v", r.Details)
	}

	// Same number in the same property and building conflicts; elsewhere it doesn't.
	_, err = svc.CreateRoom(ctx, ws, d)
	wantKind(t, err, apperr.KindConflict)
	d.Building = "B"
	if _, err := svc.CreateRoom(ctx, ws, d); err != nil {
		t.Fatalf("same number in another building: %v", err)
	}
	if _, err := svc.CreateRoom(ctx, ws, room("Noble", "1203")); err != nil {
		t.Fatalf("same number in another property: %v", err)
	}

	// Updating writes zero values too.
	d.Building, d.Rent, d.Amenities = "A", nil, nil
	r, err = svc.UpdateRoom(ctx, ws, r.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if r.Rent != nil || len(r.Amenities) != 0 {
		t.Errorf("update didn't replace fields: rent %v amenities %v", r.Rent, r.Amenities)
	}

	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r, err = svc.ChangeRoomStatus(ctx, ws, r.ID, entity.StatusOccupied, &from)
	if err != nil || r.Status != entity.StatusOccupied || r.AvailableFrom != nil {
		t.Fatalf("status change: %v %v (%v)", r.Status, r.AvailableFrom, err)
	}

	ideo, err := svc.ListRooms(ctx, ws, port.Filter{PropertyName: "Ideo"})
	if err != nil || len(ideo) != 2 {
		t.Fatalf("filter by property: %d rooms (%v)", len(ideo), err)
	}
	occupied, err := svc.ListRooms(ctx, ws, port.Filter{Status: entity.StatusOccupied})
	if err != nil || len(occupied) != 1 {
		t.Fatalf("filter by status: %d rooms (%v)", len(occupied), err)
	}

	if err := svc.DeleteRoom(ctx, ws, r.ID); err != nil {
		t.Fatal(err)
	}
	_, err = svc.GetRoom(ctx, ws, r.ID)
	wantKind(t, err, apperr.KindNotFound)
}

func TestWorkspaceIsolation(t *testing.T) {
	svc, a, b := setup(t)
	ctx := context.Background()

	r, err := svc.CreateRoom(ctx, a, room("A's condo", "101"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.GetRoom(ctx, b, r.ID)
	wantKind(t, err, apperr.KindNotFound)
	_, err = svc.UpdateRoom(ctx, b, r.ID, room("Mine now", "101"))
	wantKind(t, err, apperr.KindNotFound)
	_, err = svc.ChangeRoomStatus(ctx, b, r.ID, entity.StatusUnlisted, nil)
	wantKind(t, err, apperr.KindNotFound)
	wantKind(t, svc.DeleteRoom(ctx, b, r.ID), apperr.KindNotFound)

	rooms, err := svc.ListRooms(ctx, b, port.Filter{})
	if err != nil || len(rooms) != 0 {
		t.Fatalf("B sees %d rooms (%v)", len(rooms), err)
	}
	// B may use the same property and number.
	if _, err := svc.CreateRoom(ctx, b, room("A's condo", "101")); err != nil {
		t.Fatal(err)
	}
}

// jpeg is enough of a JPEG for content sniffing.
func jpeg() []byte { return append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 60)...) }

// addPhoto does all three steps for one file that claims to be a JPEG.
func addPhoto(t *testing.T, svc *service.Service, files *memory, ws, rid uuid.UUID, body []byte) (*entity.Room, error) {
	t.Helper()
	ctx := context.Background()
	up, err := svc.CreatePhotoUpload(ctx, ws, rid, "image/jpeg", int64(len(body)))
	if err != nil {
		return nil, err
	}
	files.put(up.URL, body)
	return svc.AddPhoto(ctx, ws, rid, up.ID)
}

func TestPhotos(t *testing.T) {
	svc, ws, other, files := setupWithFiles(t)
	ctx := context.Background()
	r, err := svc.CreateRoom(ctx, ws, room("Ideo", "1203"))
	if err != nil {
		t.Fatal(err)
	}
	rid := r.ID

	for i := range entity.MaxPhotos {
		if r, err = addPhoto(t, svc, files, ws, rid, jpeg()); err != nil {
			t.Fatalf("photo %d: %v", i+1, err)
		}
	}
	if len(r.Photos) != entity.MaxPhotos || !strings.HasPrefix(r.Photos[0].URL, "https://files.test/workspaces/") {
		t.Fatalf("got %d photos, first URL %q", len(r.Photos), r.Photos[0].URL)
	}
	if n := len(files.files); n != entity.MaxPhotos {
		t.Errorf("%d files stored; pending uploads should be gone", n)
	}
	_, err = svc.CreatePhotoUpload(ctx, ws, rid, "image/jpeg", 10)
	wantKind(t, err, apperr.KindValidation) // over the limit

	first, last := r.Photos[0], r.Photos[len(r.Photos)-1]
	if _, ok := files.files[first.Key]; !ok {
		t.Fatal("file not stored")
	}

	// Adding the same upload again changes nothing.
	if again, err := svc.AddPhoto(ctx, ws, rid, last.ID); err != nil || len(again.Photos) != entity.MaxPhotos {
		t.Fatalf("repeated add: %v", err)
	}

	// Moving the last photo to the front makes it the cover.
	ids := []uuid.UUID{last.ID}
	for _, p := range r.Photos[:len(r.Photos)-1] {
		ids = append(ids, p.ID)
	}
	if r, err = svc.ReorderPhotos(ctx, ws, rid, ids); err != nil {
		t.Fatal(err)
	}
	if r.Photos[0].ID != last.ID {
		t.Errorf("cover is %v, want %v", r.Photos[0].ID, last.ID)
	}
	_, err = svc.ReorderPhotos(ctx, ws, rid, ids[1:])
	wantKind(t, err, apperr.KindValidation) // a photo missing from the order

	if r, err = svc.RemovePhoto(ctx, ws, rid, first.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.Photos) != entity.MaxPhotos-1 {
		t.Errorf("%d photos after removing one", len(r.Photos))
	}
	if _, ok := files.files[first.Key]; ok {
		t.Error("the removed photo's file should be gone")
	}

	// Not an image, whatever it was announced as: refused and removed.
	before := len(files.files)
	_, err = addPhoto(t, svc, files, ws, rid, []byte("<html>not a photo</html>"))
	wantKind(t, err, apperr.KindValidation)
	if n := len(files.files); n != before {
		t.Errorf("a refused upload left files behind: %d, was %d", n, before)
	}

	// Types and sizes that are never accepted get no URL.
	for _, bad := range []struct {
		contentType string
		size        int64
	}{{"text/plain", 5}, {"image/jpeg", 0}, {"image/jpeg", entity.MaxPhotoBytes + 1}} {
		_, err = svc.CreatePhotoUpload(ctx, ws, rid, bad.contentType, bad.size)
		wantKind(t, err, apperr.KindValidation)
	}

	// Adding before the file has arrived.
	up, err := svc.CreatePhotoUpload(ctx, ws, rid, "image/jpeg", int64(len(jpeg())))
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AddPhoto(ctx, ws, rid, up.ID)
	wantKind(t, err, apperr.KindValidation)
	files.put(up.URL, jpeg())

	// Another workspace can't touch them.
	_, err = svc.CreatePhotoUpload(ctx, other, rid, "image/jpeg", 10)
	wantKind(t, err, apperr.KindNotFound)
	_, err = svc.AddPhoto(ctx, other, rid, up.ID)
	wantKind(t, err, apperr.KindNotFound)
	_, err = svc.RemovePhoto(ctx, other, rid, last.ID)
	wantKind(t, err, apperr.KindNotFound)

	// Nor can the upload be moved to another room.
	second, err := svc.CreateRoom(ctx, ws, room("Ideo", "1204"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AddPhoto(ctx, ws, second.ID, up.ID)
	wantKind(t, err, apperr.KindValidation)
	if r, err = svc.AddPhoto(ctx, ws, rid, up.ID); err != nil || len(r.Photos) != entity.MaxPhotos {
		t.Fatalf("adding the finished upload: %v", err)
	}
}
