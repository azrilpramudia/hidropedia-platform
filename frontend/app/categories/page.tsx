import Link from "next/link";
import { getPublicCategories } from "@/lib/api/public-content";
import { createPageMetadata } from "@/lib/seo/page-metadata";

export const metadata = createPageMetadata({
  title: "Kategori Pertanian",
  description:
    "Jelajahi materi Hidropedia berdasarkan kategori pertanian modern.",
  canonical: "/categories",
});

export default async function CategoriesPage() {
  const result = await getPublicCategories();
  const categories = result.data ?? [];

  return (
    <section className="mx-auto w-[calc(100%-2rem)] max-w-content py-10 md:w-[calc(100%-4rem)] md:py-16 xl:w-[calc(100%-5rem)]">
      <header className="mb-8 max-w-[680px] md:mb-10">
        <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
          Jelajahi pengetahuan
        </span>
        <h1 className="mt-3 text-h1 font-bold leading-[1.08] tracking-[-0.05em] text-foreground dark:text-dark-foreground">
          Kategori
        </h1>
        <p className="mt-4 text-body text-foreground-muted dark:text-dark-foreground-muted">
          Temukan artikel berdasarkan topik pertanian yang ingin kamu pelajari.
        </p>
      </header>

      {result.unavailable ? (
        <div className="rounded-card border border-dashed border-border px-6 py-12 text-center dark:border-dark-border">
          <h2 className="text-h3 font-bold text-foreground dark:text-dark-foreground">
            Kategori belum dapat dimuat
          </h2>
          <p className="mt-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
            Koneksi ke layanan kategori sedang bermasalah. Silakan coba kembali beberapa saat lagi.
          </p>
        </div>
      ) : categories.length ? (
        <ul className="grid list-none grid-cols-1 gap-4 p-0 sm:grid-cols-2 xl:grid-cols-3 xl:gap-6">
          {categories.map((category, index) => (
            <li key={category.id ?? category.slug}>
              <Link
                className="group flex h-full min-h-[200px] flex-col rounded-card border border-border bg-surface p-5 text-foreground no-underline transition-colors hover:border-secondary dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground dark:hover:border-dark-primary"
                href={`/categories/${category.slug}`}
              >
                <span className="flex items-center justify-between text-caption font-bold uppercase tracking-[0.1em] text-secondary">
                  <span>Topik {String(index + 1).padStart(2, "0")}</span>
                  <span aria-hidden="true" className="text-base transition-transform group-hover:translate-x-1 group-hover:-translate-y-1">↗</span>
                </span>
                <h2 className="mt-8 text-h3 font-bold tracking-[-0.03em] group-hover:text-primary dark:group-hover:text-dark-primary">
                  {category.name}
                </h2>
                <p className="mt-2 line-clamp-3 text-sm leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
                  {category.description || "Jelajahi artikel dan panduan dalam kategori ini."}
                </p>
              </Link>
            </li>
          ))}
        </ul>
      ) : (
        <div className="rounded-card border border-dashed border-border px-6 py-12 text-center dark:border-dark-border">
          <h2 className="text-h3 font-bold text-foreground dark:text-dark-foreground">
            Belum ada kategori
          </h2>
          <p className="mt-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
            Kategori akan ditampilkan setelah tersedia.
          </p>
        </div>
      )}
    </section>
  );
}
