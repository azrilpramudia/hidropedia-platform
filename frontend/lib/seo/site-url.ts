export function getSiteUrl(): URL {
  const configuredUrl = process.env.NEXT_PUBLIC_SITE_URL?.trim();
  return new URL(configuredUrl || "http://localhost:3000");
}
