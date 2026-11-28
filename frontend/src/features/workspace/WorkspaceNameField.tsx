import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export function WorkspaceNameField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor="new-ws-name">Name</Label>
      <Input
        id="new-ws-name"
        autoFocus
        required
        maxLength={100}
        placeholder="Enter Workspace Name"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}
