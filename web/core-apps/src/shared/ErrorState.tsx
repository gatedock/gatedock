type ErrorStateProps = {
  message: string;
};

/** Shown when a fetch fails. */
export function ErrorState({ message }: ErrorStateProps) {
  return (
    <div className="gd-error" role="alert">
      {message}
    </div>
  );
}
