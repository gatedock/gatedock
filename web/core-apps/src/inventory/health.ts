/** Health column label. Disabled Docked Apps show disabled instead of healthy/down. */
export function healthLabel(app: { enabled?: boolean; healthy: boolean }): "disabled" | "healthy" | "down" {
  if (app.enabled === false) return "disabled";
  return app.healthy ? "healthy" : "down";
}
