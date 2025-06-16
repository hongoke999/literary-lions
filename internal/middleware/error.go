package middleware

/*
	Prevents the server from crashing due to unhandled panics.

	Returns proper HTTP 4XX/5XX responses.

	Gracefully renders error pages or logs problems.
*/