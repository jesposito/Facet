export const WRITE_TIMEOUT_MS = 30_000;
// Attachments can run to 50 MB each, so a Save carrying files gets longer than a plain write.
export const UPLOAD_TIMEOUT_MS = 600_000;
export function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}
