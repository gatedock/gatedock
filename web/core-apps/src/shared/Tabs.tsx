type TabsProps = {
  labels: string[];
  active: number;
  onChange: (index: number) => void;
};

/** In-app tabs. Core Docked Apps own their own sub-views (RFC 02). */
export function Tabs({ labels, active, onChange }: TabsProps) {
  return (
    <div className="gd-tabs">
      {labels.map((label, index) => (
        <button
          key={label}
          type="button"
          className={index === active ? "active" : undefined}
          onClick={() => onChange(index)}
        >
          {label}
        </button>
      ))}
    </div>
  );
}
