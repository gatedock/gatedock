import { navItemHTML, navItemText } from "../navLabel";

type NavLabelProps = {
  html: string;
  className?: string;
};

/** Render a sanitized nav label. Unsanitized HTML is never assigned to the DOM. */
export function NavLabel({ html, className }: NavLabelProps) {
  return <span className={className} dangerouslySetInnerHTML={{ __html: navItemHTML({ label: html }) }} />;
}

export function navPlain(item: { label: string; label_text?: string }): string {
  return navItemText(item);
}
