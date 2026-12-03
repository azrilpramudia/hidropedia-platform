import { ArticleGrid } from "@/components/articles/article-grid";
import { CategoryFilters } from "@/components/articles/category-filters";
import { ArticleSearchForm } from "@/components/articles/article-search-form";
import { Pagination } from "@/components/articles/pagination";
import { createPageMetadata } from "@/lib/seo/page-metadata";
import {
  getPublicArticles,
  getPublicCategories,
} from "@/lib/api/public-content";

type Props = {
  searchParams: Promise<{
    category?: string | string[];
    page?: string | string[];
    q?: string | string[];
  }>;
};

function firstValue(value?: string | string[]) {
  return Array.isArray(value) ? value[0] : value;
}

function safePage(value?: string | string[]) {
  const page = Number.parseInt(firstValue(value) ?? "1", 10);
  return Number.isInteger(page) && page > 0 ? Math.min(page, 100_000) : 1;
}

export async function generateMetadata({ searchParams }: Props) {
  const params = await searchParams;
  const query = (firstValue(params.q) ?? "").trim();

  return createPageMetadata({
    title: "Artikel Pertanian Modern",
    description:
      "Jelajahi panduan hidroponik dan pertanian modern dari Hidropedia.",
    canonical: "/articles",
    noIndex: Boolean(
      firstValue(params.category) || query || safePage(params.page) > 1,
    ),
  });
}

export default async function ArticlesPage({ searchParams }: Props) {
  const params = await searchParams;
  const selectedSlug = firstValue(params.category);
  const query = (firstValue(params.q) ?? "").trim().slice(0, 120);
  const currentPage = safePage(params.page);
  const [articlesResult, categoriesResult] = await Promise.all([
    getPublicArticles({ category: selectedSlug, page: currentPage, q: query }),
    getPublicCategories(),
  ]);

  const categories = categoriesResult.data ?? [];
  const selectedCategory = categories.find((item) => item.slug === selectedSlug);
  const articles = articlesResult.data?.articles ?? [];
  const hasLoadError = articlesResult.unavailable || categoriesResult.unavailable;

  return (
    <section className="mx-auto w-[calc(100%-2rem)] max-w-content py-10 md:w-[calc(100%-4rem)] md:py-16 xl:w-[calc(100%-5rem)]">
      <header className="mb-8 md:mb-10">
        <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
          Ruang belajar
        </span>
        <h1 className="mt-3 break-words text-h1 font-bold leading-[1.08] tracking-[-0.05em] text-foreground dark:text-dark-foreground">
          {query
            ? selectedCategory
              ? `Hasil pencarian di ${selectedCategory.name}`
              : "Hasil pencarian"
            : selectedCategory
              ? `Artikel ${selectedCategory.name}`
              : "Artikel"}
        </h1>
        <p className="mt-4 max-w-[640px] text-body text-foreground-muted dark:text-dark-foreground-muted">
          Panduan dan wawasan seputar hidroponik serta pertanian modern.
        </p>
      </header>

      <div className="mb-6 md:mb-8">
        <ArticleSearchForm category={selectedSlug} defaultQuery={query} />
      </div>

      {categories.length > 0 && (
        <div className="mb-8 md:mb-10">
          <CategoryFilters categories={categories} query={query} selectedSlug={selectedSlug} />
        </div>
      )}

      {hasLoadError && !articlesResult.data ? (
        <div className="rounded-card border border-dashed border-border px-6 py-12 text-center dark:border-dark-border">
          <h2 className="text-h3 font-bold text-foreground dark:text-dark-foreground">
            Artikel belum dapat dimuat
          </h2>
          <p className="mx-auto mt-2 max-w-[480px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
            Koneksi ke layanan artikel sedang bermasalah. Silakan coba kembali beberapa saat lagi.
          </p>
        </div>
      ) : (
        <>
          {hasLoadError && (
            <p className="mb-5 text-sm text-foreground-muted dark:text-dark-foreground-muted">
              Filter kategori belum dapat dimuat.
            </p>
          )}
          <ArticleGrid
            articles={articles}
            emptyMessage={
              query
                ? "Coba kata kunci lain atau hapus filter kategori untuk memperluas hasil."
                : selectedSlug
                  ? "Belum ada artikel terbit pada kategori ini."
                  : "Artikel yang sudah diterbitkan akan tampil di sini."
            }
            emptyTitle={query ? "Tidak ada artikel yang cocok" : selectedSlug ? "Belum ada artikel di kategori ini" : "Belum ada artikel"}
          />
          {articlesResult.data?.pagination && (
            <Pagination
              action="/articles"
              category={selectedSlug}
              currentPage={currentPage}
              pagination={articlesResult.data.pagination}
              query={query}
            />
          )}
        </>
      )}
    </section>
  );
}
