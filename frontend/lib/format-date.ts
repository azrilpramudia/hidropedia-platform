export function formatDate(value: string | null, fallback = "") {
  if (!value) return fallback;
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? fallback
    : new Intl.DateTimeFormat("id-ID", { dateStyle: "medium" }).format(date);
}
