import Link from "next/link";
import type { Category } from "@/types/content";

type Props = { categories: Category[]; selectedSlug?: string; query?: string };

const baseClass = "shrink-0 rounded-full border px-4 py-2 text-sm font-semibold no-underline transition-colors";

export function CategoryFilters({ categories, selectedSlug, query }: Props) {
  const querySuffix = query ? `&q=${encodeURIComponent(query)}` : "";
  return (
    <nav aria-label="Filter artikel berdasarkan kategori" className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-2 md:mx-0 md:flex-wrap md:overflow-visible md:px-0">
      <Link
        aria-current={!selectedSlug ? "page" : undefined}
        className={`${baseClass} ${!selectedSlug ? "border-primary bg-primary text-white dark:border-dark-primary dark:bg-dark-primary dark:text-dark-background" : "border-border bg-surface text-foreground-muted hover:border-primary hover:text-primary dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground-muted dark:hover:border-dark-primary dark:hover:text-dark-primary"}`}
        href={query ? `/articles?q=${encodeURIComponent(query)}` : "/articles"}
      >
        Semua topik
      </Link>
      {categories.map((category) => {
        const selected = selectedSlug === category.slug;
        return (
          <Link
            aria-current={selected ? "page" : undefined}
            className={`${baseClass} ${selected ? "border-primary bg-primary text-white dark:border-dark-primary dark:bg-dark-primary dark:text-dark-background" : "border-border bg-surface text-foreground-muted hover:border-primary hover:text-primary dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground-muted dark:hover:border-dark-primary dark:hover:text-dark-primary"}`}
            href={`/articles?category=${encodeURIComponent(category.slug)}${querySuffix}`}
            key={category.id ?? category.slug}
          >
            {category.name}
          </Link>
        );
      })}
    </nav>
  );
}
