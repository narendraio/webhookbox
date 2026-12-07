import { NextResponse, type NextRequest } from "next/server";

// Where the Go API is reachable from the dashboard server (read at runtime).
const API_INTERNAL_URL = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

const PUBLIC_PATHS = ["/login", "/register"];

export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;

  // Same-origin API: forward /api/* to the Go API so the session cookie stays first-party.
  if (pathname.startsWith("/api/")) {
    return NextResponse.rewrite(new URL(pathname + search, API_INTERNAL_URL));
  }

  // Optimistic check only; the API is the source of truth for authentication.
  const hasSession = request.cookies.has("wb_session");
  const isPublic = PUBLIC_PATHS.includes(pathname) || pathname.startsWith("/share/");
  if (!hasSession && !isPublic) {
    const url = new URL("/login", request.url);
    if (pathname !== "/") url.searchParams.set("next", pathname + search);
    return NextResponse.redirect(url);
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
