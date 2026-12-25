type EmptyStateProps = {
  children: string;
};

/** Shown when a list or catalog has nothing to display. */
export function EmptyState({ children }: EmptyStateProps) {
  return <div className="gd-empty gd-muted">{children}</div>;
}
