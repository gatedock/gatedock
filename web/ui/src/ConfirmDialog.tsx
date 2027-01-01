import { Dialog } from "./Dialog";
import { TokenButton } from "./TokenButton";

export type ConfirmDialogProps = {
  open: boolean;
  title: string;
  body: string;
  confirmLabel: string;
  anchor: HTMLElement | null;
  busy?: boolean;
  onCancel: () => void;
  onConfirm: () => void;
};

/** Shared confirmation dialog with Cancel and a danger confirm action. */
export function ConfirmDialog({
  open,
  title,
  body,
  confirmLabel,
  anchor,
  busy = false,
  onCancel,
  onConfirm,
}: ConfirmDialogProps) {
  return (
    <Dialog
      open={open}
      title={title}
      anchor={anchor}
      onClose={onCancel}
      footer={
        <>
          <TokenButton disabled={busy} onClick={onCancel}>
            Cancel
          </TokenButton>
          <TokenButton className="gd-token-btn-danger" disabled={busy} onClick={onConfirm}>
            {confirmLabel}
          </TokenButton>
        </>
      }
    >
      <p>{body}</p>
    </Dialog>
  );
}
