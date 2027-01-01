import { validateAppId } from "../slug.ts";

export type AppFormValues = {
  id: string;
  baseURL: string;
  metadataURL: string;
};

export type AppFormErrors = {
  id?: string;
  baseURL?: string;
  metadataURL?: string;
};

/** Client checks used before Add or Edit submits. */
export function appFormErrors(form: AppFormValues): AppFormErrors {
  const errors: AppFormErrors = {};
  if (!form.id.trim()) errors.id = "App ID is required.";
  else {
    const idError = validateAppId(form.id);
    if (idError) errors.id = idError;
  }
  if (!form.baseURL.trim()) errors.baseURL = "Base URL is required.";
  const metadata = form.metadataURL.trim();
  if (metadata) {
    try {
      const parsed = new URL(metadata);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        errors.metadataURL = "Metadata URL must be an absolute http or https URL.";
      }
    } catch {
      errors.metadataURL = "Metadata URL must be an absolute http or https URL.";
    }
  }
  return errors;
}

export function appFormValid(form: AppFormValues): boolean {
  return Object.keys(appFormErrors(form)).length === 0;
}
