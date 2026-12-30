export const dynamic = "force-dynamic";

export function GET() {
  return Response.json({
    status: "ok",
    app: process.env.APP_NAME,
    source_sha: process.env.NANTTY_SOURCE_SHA,
  }, { headers: { "Cache-Control": "no-store, max-age=0" } });
}
