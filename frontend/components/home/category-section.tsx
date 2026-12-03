import Link from "next/link";
import type { Category } from "@/types/content";

const iconTones = [
  "bg-surface-muted text-primary dark:bg-dark-surface-muted dark:text-dark-primary",
  "bg-topic-olive text-warning dark:bg-dark-surface-muted dark:text-dark-primary",
  "bg-topic-sage text-secondary dark:bg-dark-surface-muted dark:text-dark-primary",
  "bg-topic-sky text-[#5c7097] dark:bg-dark-surface-muted dark:text-dark-primary",
];
const symbols = ["⌁", "✳", "⌂", "↗"];

type Props = { categories: Category[]; hasLoadError?: boolean };

export function CategorySection({
  categories,
  hasLoadError = false,
}: Props) {
  return (
    <section
      aria-labelledby="topics-title"
      className="bg-surface py-12 dark:bg-dark-surface md:py-16"
    >
      <div className="mx-auto w-[calc(100%-2rem)] max-w-content md:w-[calc(100%-4rem)] xl:w-[calc(100%-5rem)]">
        <div className="mb-6 flex flex-col items-start gap-3 md:mb-8 md:flex-row md:items-end md:justify-between md:gap-6">
          <div>
            <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
              Jelajahi pengetahuan
            </span>
            <h2
              className="mt-2 max-w-[600px] text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground"
              id="topics-title"
            >
              Mulai dari topik yang menarik bagimu
            </h2>
          </div>
          <Link
            className="shrink-0 pb-1 text-sm font-semibold text-primary no-underline hover:underline hover:underline-offset-4 dark:text-dark-primary"
            href="/categories"
          >
            Semua kategori <span aria-hidden="true">→</span>
          </Link>
        </div>
        {categories.length ? (
          <ul className="grid list-none grid-cols-1 gap-2 p-0 md:grid-cols-2 md:gap-4 xl:grid-cols-4">
            {categories.slice(0, 4).map((category, index) => (
              <li key={category.id ?? category.slug}>
                <Link
                  className="group flex min-h-[138px] items-center gap-3 rounded-card border border-border bg-surface p-3 text-foreground no-underline transition-colors hover:border-secondary md:items-start md:p-4 dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground dark:hover:border-dark-primary"
                  href={`/categories/${category.slug}`}
                >
                  <span
                    aria-hidden="true"
                    className={`grid size-[42px] shrink-0 place-items-center rounded-input text-2xl ${iconTones[index % iconTones.length]}`}
                  >
                    {symbols[index % symbols.length]}
                  </span>
                  <span className="grid gap-1 md:pt-1">
                    <strong className="text-sm leading-snug">{category.name}</strong>
                    {category.description && (
                      <span className="line-clamp-2 text-caption leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
                        {category.description}
                      </span>
                    )}
                  </span>
                  <span aria-hidden="true" className="ml-auto text-sm text-foreground-muted dark:text-dark-foreground-muted">↗</span>
                </Link>
              </li>
            ))}
          </ul>
        ) : (
          <div className="rounded-card border border-dashed border-border p-6 text-center dark:border-dark-border">
            <p className="m-0 font-semibold text-foreground dark:text-dark-foreground">
              {hasLoadError ? "Kategori belum dapat dimuat" : "Belum ada kategori"}
            </p>
            <p className="mt-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
              {hasLoadError
                ? "Koneksi ke layanan kategori sedang bermasalah. Silakan coba kembali beberapa saat lagi."
                : "Kategori akan muncul di sini setelah tersedia."}
            </p>
          </div>
        )}
      </div>
    </section>
  );
}
