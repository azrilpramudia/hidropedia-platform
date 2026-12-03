import Link from "next/link";
import type { Pagination as PaginationMeta } from "@/types/content";

type Props = {
  action: string;
  currentPage: number;
  pagination: PaginationMeta | null;
  category?: string;
  query?: string;
};

const pageLink =
  "inline-flex min-h-10 min-w-10 items-center justify-center rounded-input border border-border px-3 text-sm font-semibold text-foreground no-underline hover:border-primary hover:text-primary dark:border-dark-border dark:text-dark-foreground dark:hover:border-dark-primary dark:hover:text-dark-primary";
const activePage = "border-primary bg-primary text-white hover:border-primary hover:text-white dark:border-dark-primary dark:bg-dark-primary dark:text-dark-background";

function makeHref(action: string, page: number, category?: string, query?: string) {
  const params = new URLSearchParams();
  if (page > 1) params.set("page", String(page));
  if (category) params.set("category", category);
  if (query) params.set("q", query);
  const search = params.toString();
  return search ? `${action}?${search}` : action;
}

export function Pagination({ action, currentPage, pagination, category, query }: Props) {
  const totalPages = pagination?.total_pages ?? 0;
  if (totalPages <= 1) return null;

  const start = Math.max(1, currentPage - 2);
  const end = Math.min(totalPages, currentPage + 2);
  const pages = Array.from({ length: end - start + 1 }, (_, index) => start + index);

  return (
    <nav aria-label="Navigasi halaman artikel" className="mt-10 flex flex-col items-center gap-4 sm:flex-row sm:justify-between">
      <p className="m-0 text-caption text-foreground-muted dark:text-dark-foreground-muted">
        Halaman {currentPage} dari {totalPages}
      </p>
      <ul className="flex list-none flex-wrap items-center justify-center gap-2 p-0">
        <li>
          {currentPage > 1 ? (
            <Link
              aria-label="Halaman sebelumnya"
              className={pageLink}
              href={makeHref(action, currentPage - 1, category, query)}
              rel="prev"
            >
              ←
            </Link>
          ) : (
            <span aria-disabled="true" className={`${pageLink} cursor-not-allowed opacity-40`}>←</span>
          )}
        </li>
        {start > 1 && (
          <>
            <li><PageNumber action={action} category={category} page={1} query={query} /></li>
            {start > 2 && <li aria-hidden="true" className="px-1 text-foreground-muted">…</li>}
          </>
        )}
        {pages.map((page) => (
          <li key={page}>
            <PageNumber
              action={action}
              category={category}
              currentPage={currentPage}
              page={page}
              query={query}
            />
          </li>
        ))}
        {end < totalPages && (
          <>
            {end < totalPages - 1 && <li aria-hidden="true" className="px-1 text-foreground-muted">…</li>}
            <li><PageNumber action={action} category={category} page={totalPages} query={query} /></li>
          </>
        )}
        <li>
          {currentPage < totalPages ? (
            <Link
              aria-label="Halaman berikutnya"
              className={pageLink}
              href={makeHref(action, currentPage + 1, category, query)}
              rel="next"
            >
              →
            </Link>
          ) : (
            <span aria-disabled="true" className={`${pageLink} cursor-not-allowed opacity-40`}>→</span>
          )}
        </li>
      </ul>
    </nav>
  );
}

function PageNumber({
  action,
  category,
  currentPage,
  page,
  query,
}: {
  action: string;
  category?: string;
  currentPage?: number;
  page: number;
  query?: string;
}) {
  const active = page === currentPage;
  return (
    <Link
      aria-current={active ? "page" : undefined}
      className={`${pageLink} ${active ? activePage : ""}`}
      href={makeHref(action, page, category, query)}
    >
      {page}
    </Link>
  );
}
