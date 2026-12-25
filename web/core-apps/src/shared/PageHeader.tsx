type PageHeaderProps = {
  title: string;
  description?: string;
};

/** Title and optional one-line explanation at the top of a Core Docked App. */
export function PageHeader({ title, description }: PageHeaderProps) {
  return (
    <header className="gd-page-header">
      <h1>{title}</h1>
      {description ? <p>{description}</p> : null}
    </header>
  );
}
