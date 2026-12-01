import { OptionLabel } from "@/components/ui/option-label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

export type SelectOption<T extends string> = { value: T; label: string; description?: string };

/** The app's dropdown for choosing one value: pass the options and it does the rest. */
export function SelectField<T extends string>({
  value,
  options,
  onChange,
  id,
  placeholder,
  icon,
  disabled,
  size,
  className,
}: {
  value: T | null;
  options: SelectOption<T>[];
  onChange: (value: T) => void;
  /** Pair with `<Label htmlFor>`. */
  id?: string;
  placeholder?: string;
  /** Shown before the chosen value. */
  icon?: React.ReactNode;
  disabled?: boolean;
  size?: "sm" | "default";
  className?: string;
}) {
  return (
    <Select items={options} value={value} onValueChange={(v) => v && onChange(v as T)} disabled={disabled}>
      <SelectTrigger id={id} size={size} className={className}>
        {icon}
        <SelectValue placeholder={placeholder} />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={o.value} value={o.value}>
            <OptionLabel label={o.label} description={o.description} />
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
