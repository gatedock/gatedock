import { IconButton } from "./IconButton";

type DialogCloseButtonProps = {
  onClick: () => void;
};

/** Lucide X paths, inlined so the shared UI package stays free of lucide-react. */
function CloseIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M18 6 6 18" />
      <path d="m6 6 12 12" />
    </svg>
  );
}

/** Icon-only header close control for dialogs. Accessible name and tooltip are Close. */
export function DialogCloseButton({ onClick }: DialogCloseButtonProps) {
  return (
    <IconButton label="Close" className="gd-dialog-close" onClick={onClick}>
      <CloseIcon />
    </IconButton>
  );
}
