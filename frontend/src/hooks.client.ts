/** @type {import('@sveltejs/kit/hooks').HandleClientError} */
export function handleError({
	error,
	event,
	status,
	message
}: {
	error: unknown;
	event: { url: { href: string } };
	status: number;
	message: string;
}) {
	console.error('[HOOKS CLIENT] Client error:', { status, message, url: event?.url?.href, error });

	return {
		message: message || 'An error occurred'
	};
}
