package service_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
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
	localstorage "rental-management/backend/internal/platform/storage/local"
)

// setup returns the service and two workspaces, to check neither can reach the other's rooms.
func setup(t *testing.T) (*service.Service, uuid.UUID, uuid.UUID) {
	svc, a, b, _ := setupWithFiles(t)
	return svc, a, b
}

// setupWithFiles also returns the directory photos are stored in.
func setupWithFiles(t *testing.T) (*service.Service, uuid.UUID, uuid.UUID, string) {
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
	dir := t.TempDir()
	files, err := localstorage.New(dir, "/files")
	if err != nil {
		t.Fatal(err)
	}
	return service.New(roompg.NewRepository(db), files, database.NewTxManager(db)), a.WorkspaceID, b.WorkspaceID, dir
}

func wantKind(t *testing.T, err error, kind apperr.Kind) {
	t.Helper()
	if err == nil || apperr.KindOf(err) != kind {
		t.Fatalf("want %s error, got %v", kind, err)
	}
}

func room(project, number string) entity.Details {
	return entity.Details{ProjectName: project, Number: number, Type: "studio", Status: entity.StatusAvailable}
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

	// Same number in the same project and building conflicts; elsewhere it doesn't.
	_, err = svc.CreateRoom(ctx, ws, d)
	wantKind(t, err, apperr.KindConflict)
	d.Building = "B"
	if _, err := svc.CreateRoom(ctx, ws, d); err != nil {
		t.Fatalf("same number in another building: %v", err)
	}
	if _, err := svc.CreateRoom(ctx, ws, room("Noble", "1203")); err != nil {
		t.Fatalf("same number in another project: %v", err)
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

	ideo, err := svc.ListRooms(ctx, ws, port.Filter{ProjectName: "Ideo"})
	if err != nil || len(ideo) != 2 {
		t.Fatalf("filter by project: %d rooms (%v)", len(ideo), err)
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
	// B may use the same project and number.
	if _, err := svc.CreateRoom(ctx, b, room("A's condo", "101")); err != nil {
		t.Fatal(err)
	}
}

// jpeg is enough of a JPEG for content sniffing.
func jpeg() port.PhotoUpload {
	b := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 60)...)
	return port.PhotoUpload{Body: bytes.NewReader(b), Size: int64(len(b)), ContentType: "image/jpeg"}
}

func TestPhotos(t *testing.T) {
	svc, ws, other, dir := setupWithFiles(t)
	ctx := context.Background()
	r, err := svc.CreateRoom(ctx, ws, room("Ideo", "1203"))
	if err != nil {
		t.Fatal(err)
	}

	for i := range entity.MaxPhotos {
		if r, err = svc.AddPhoto(ctx, ws, r.ID, jpeg()); err != nil {
			t.Fatalf("photo %d: %v", i+1, err)
		}
	}
	if len(r.Photos) != entity.MaxPhotos || !strings.HasPrefix(r.Photos[0].URL, "/files/workspaces/") {
		t.Fatalf("got %d photos, first URL %q", len(r.Photos), r.Photos[0].URL)
	}
	_, err = svc.AddPhoto(ctx, ws, r.ID, jpeg())
	wantKind(t, err, apperr.KindValidation) // over the limit

	first, last := r.Photos[0], r.Photos[len(r.Photos)-1]
	if _, err := os.Stat(filepath.Join(dir, first.Key)); err != nil {
		t.Fatalf("file not stored: %v", err)
	}

	// Moving the last photo to the front makes it the cover.
	ids := []uuid.UUID{last.ID}
	for _, p := range r.Photos[:len(r.Photos)-1] {
		ids = append(ids, p.ID)
	}
	if r, err = svc.ReorderPhotos(ctx, ws, r.ID, ids); err != nil {
		t.Fatal(err)
	}
	if r.Photos[0].ID != last.ID {
		t.Errorf("cover is %v, want %v", r.Photos[0].ID, last.ID)
	}
	_, err = svc.ReorderPhotos(ctx, ws, r.ID, ids[1:])
	wantKind(t, err, apperr.KindValidation) // a photo missing from the order

	if r, err = svc.RemovePhoto(ctx, ws, r.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.Photos) != entity.MaxPhotos-1 {
		t.Errorf("%d photos after removing one", len(r.Photos))
	}
	if _, err := os.Stat(filepath.Join(dir, first.Key)); !os.IsNotExist(err) {
		t.Errorf("file should be gone, stat says %v", err)
	}

	// Not an image.
	text := port.PhotoUpload{Body: strings.NewReader("hello"), Size: 5, ContentType: "text/plain"}
	_, err = svc.AddPhoto(ctx, ws, r.ID, text)
	wantKind(t, err, apperr.KindValidation)

	// Another workspace can't touch them.
	_, err = svc.AddPhoto(ctx, other, r.ID, jpeg())
	wantKind(t, err, apperr.KindNotFound)
	_, err = svc.RemovePhoto(ctx, other, r.ID, last.ID)
	wantKind(t, err, apperr.KindNotFound)
}
