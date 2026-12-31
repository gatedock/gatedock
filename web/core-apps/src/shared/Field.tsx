import type {
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
  TextareaHTMLAttributes,
} from "react";

type FieldProps = {
  label: string;
  hint?: ReactNode;
  error?: string;
  children: ReactNode;
};

/** Label stacked above an input, matching the API Docs Try-it forms. */
export function Field({ label, hint, error, children }: FieldProps) {
  return (
    <div className="gd-field">
      <label>
        {label}
        {children}
      </label>
      {hint ? <span className="gd-field-hint">{hint}</span> : null}
      {error ? (
        <span className="gd-field-error" role="alert">
          {error}
        </span>
      ) : null}
    </div>
  );
}

export function TextInput(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} />;
}

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select {...props} />;
}

export function TextArea(props: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea {...props} />;
}
