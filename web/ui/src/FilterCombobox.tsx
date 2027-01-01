import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";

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

type ListBox = {
  left: number;
  width: number;
  top?: number;
  bottom?: number;
  maxHeight: number;
};

const LIST_MAX = 192;
const GAP = 4;

/** Portal target that stays inside a mounted app's shadow root. */
function portalHost(from: Node): Element | DocumentFragment {
  const root = from.getRootNode();
  if (root instanceof ShadowRoot) return root;
  return document.body;
}

function placeList(input: HTMLElement): ListBox {
  const rect = input.getBoundingClientRect();
  const below = window.innerHeight - rect.bottom - GAP;
  const above = rect.top - GAP;
  const openUp = below < Math.min(LIST_MAX, 120) && above > below;
  const room = Math.max(80, openUp ? above : below);
  return {
    left: rect.left,
    width: rect.width,
    top: openUp ? undefined : rect.bottom + GAP,
    bottom: openUp ? window.innerHeight - rect.top + GAP : undefined,
    maxHeight: Math.min(LIST_MAX, room),
  };
}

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
  const [box, setBox] = useState<ListBox | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const blurTimer = useRef<number | null>(null);
  const selected = options.find((opt) => opt.id === value);

  useEffect(() => {
    if (!value) setQuery("");
  }, [value]);

  useEffect(() => {
    return () => {
      if (blurTimer.current != null) {
        window.clearTimeout(blurTimer.current);
        blurTimer.current = null;
      }
    };
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter(
      (opt) => opt.label.toLowerCase().includes(q) || opt.id.toLowerCase().includes(q),
    );
  }, [options, query]);

  useLayoutEffect(() => {
    if (!open || disabled) {
      setBox(null);
      return;
    }
    const input = inputRef.current;
    if (!input) return;
    const update = () => setBox(placeList(input));
    update();
    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);
    return () => {
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
    };
  }, [open, disabled, filtered.length]);

  const host = inputRef.current ? portalHost(inputRef.current) : null;
  const list =
    open && !disabled && box && host
      ? createPortal(
          <ul
            className="gd-combobox-list"
            role="listbox"
            aria-label={`${label} options`}
            style={{
              left: box.left,
              width: box.width,
              top: box.top,
              bottom: box.bottom,
              maxHeight: box.maxHeight,
            }}
          >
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
          </ul>,
          host,
        )
      : null;

  return (
    <div className="gd-combobox">
      <label className="gd-field">
        {label}
        <input
          ref={inputRef}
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
            if (blurTimer.current != null) window.clearTimeout(blurTimer.current);
            blurTimer.current = window.setTimeout(() => {
              blurTimer.current = null;
              setOpen(false);
            }, 120);
          }}
        />
      </label>
      {list}
    </div>
  );
}
