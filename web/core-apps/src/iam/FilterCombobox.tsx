import { useEffect, useMemo, useState } from "react";

export type ComboboxOption = {
  id: string;
  label: string;
};

type FilterComboboxProps = {
  label: string;
  options: ComboboxOption[];
  value: string;
  onChange: (id: string) => void;
  placeholder?: string;
  disabled?: boolean;
};

/** Type-to-filter dropdown. The chosen value must be one of the listed options. */
export function FilterCombobox({
  label,
  options,
  value,
  onChange,
  placeholder,
  disabled,
}: FilterComboboxProps) {
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const selected = options.find((opt) => opt.id === value);

  useEffect(() => {
    if (!value) setQuery("");
  }, [value]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter(
      (opt) => opt.label.toLowerCase().includes(q) || opt.id.toLowerCase().includes(q),
    );
  }, [options, query]);

  return (
    <div className="gd-combobox">
      <label className="gd-field">
        {label}
        <input
          role="combobox"
          aria-label={label}
          aria-expanded={open}
          aria-autocomplete="list"
          disabled={disabled}
          placeholder={placeholder}
          value={open ? query : selected?.label ?? query}
          onFocus={() => {
            setOpen(true);
            setQuery(selected?.label ?? "");
          }}
          onChange={(e) => {
            setOpen(true);
            setQuery(e.target.value);
            onChange("");
          }}
          onBlur={() => {
            window.setTimeout(() => setOpen(false), 120);
          }}
        />
      </label>
      {open && !disabled ? (
        <ul className="gd-combobox-list" role="listbox" aria-label={`${label} options`}>
          {filtered.length === 0 ? (
            <li className="gd-muted">No matching options</li>
          ) : (
            filtered.map((opt) => (
              <li key={opt.id}>
                <button
                  type="button"
                  role="option"
                  aria-selected={opt.id === value}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => {
                    onChange(opt.id);
                    setQuery(opt.label);
                    setOpen(false);
                  }}
                >
                  {opt.label}
                </button>
              </li>
            ))
          )}
        </ul>
      ) : null}
    </div>
  );
}
