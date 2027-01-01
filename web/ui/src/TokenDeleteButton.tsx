import { useLayoutEffect, useRef } from "react";
import { Trash2 } from "lucide-react";
import { ensureGridStyles } from "./styles";

export type TokenDeleteButtonProps = {
  name: string;
  disabled?: boolean;
  onClick: () => void;
};

/** Danger delete action for a revoked or expired token card. */
export function TokenDeleteButton({ name, disabled, onClick }: TokenDeleteButtonProps) {
  const ref = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  return (
    <button
      ref={ref}
      type="button"
      className="gd-token-delete"
      disabled={disabled}
      aria-label={`Delete ${name}`}
      onClick={onClick}
    >
      <Trash2 size={14} aria-hidden="true" /> Delete
    </button>
  );
}
