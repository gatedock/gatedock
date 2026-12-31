/** Tooltip and disabled-state copy for refresh actions on a disabled Docked App. */
export const DISABLED_REFRESH_TITLE = "Enable this Docked App to refresh";

/** Inventory treats a missing `enabled` flag as enabled. */
export function appIsEnabled(app: { enabled?: boolean } | null | undefined): boolean {
  return app?.enabled !== false;
}

/** Row Refresh metadata tooltip: the action name, or why it is disabled. */
export function refreshMetadataTitle(enabled: boolean | undefined): string {
  return enabled === false ? DISABLED_REFRESH_TITLE : "Refresh metadata";
}
