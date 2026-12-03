import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ArticleSearchForm } from "@/components/articles/article-search-form";
import { ArticleGrid } from "@/components/articles/article-grid";
import { Pagination } from "@/components/articles/pagination";
import { getPublicCategory } from "@/lib/api/public-content";
import { createPageMetadata } from "@/lib/seo/page-metadata";

type Props = {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ page?: string | string[]; q?: string | string[] }>;
};

function firstValue(value?: string | string[]) {
  return Array.isArray(value) ? value[0] : value;
}

function safePage(value?: string | string[]) {
  const page = Number.parseInt(firstValue(value) ?? "1", 10);
  return Number.isInteger(page) && page > 0 ? Math.min(page, 100_000) : 1;
}

export async function generateMetadata({
  params,
  searchParams,
}: Props): Promise<Metadata> {
  const [{ slug }, search] = await Promise.all([params, searchParams]);
  const result = await getPublicCategory(slug);
  const category = result.data?.category;
  if (!category) {
    return createPageMetadata({
      title: result.unavailable
        ? "Kategori tidak dapat dimuat"
        : "Kategori tidak ditemukan",
      description: "Kategori ini belum tersedia di Hidropedia.",
      canonical: `/categories/${encodeURIComponent(slug)}`,
      noIndex: true,
    });
  }

  const query = (firstValue(search.q) ?? "").trim();
  return createPageMetadata({
    title: category.name,
    description: category.description || `Jelajahi artikel dalam kategori ${category.name}.`,
    canonical: `/categories/${encodeURIComponent(category.slug)}`,
    noIndex: Boolean(query || safePage(search.page) > 1),
  });
}

export default async function CategoryDetailsPage({ params, searchParams }: Props) {
  const [{ slug }, search] = await Promise.all([params, searchParams]);
  const query = (firstValue(search.q) ?? "").trim().slice(0, 120);
  const currentPage = safePage(search.page);
  const result = await getPublicCategory(slug, currentPage, query);
  if (result.notFound) notFound();

  if (result.unavailable) {
    return (
      <section className="mx-auto w-[calc(100%-2rem)] max-w-content py-16 text-center md:w-[calc(100%-4rem)] md:py-24">
        <h1 className="text-h2 font-bold text-foreground dark:text-dark-foreground">
          Kategori belum dapat dimuat
        </h1>
        <p className="mt-3 text-foreground-muted dark:text-dark-foreground-muted">
          Koneksi ke layanan kategori sedang bermasalah. Silakan coba kembali beberapa saat lagi.
        </p>
        <Link className="mt-6 inline-flex text-sm font-semibold text-primary dark:text-dark-primary" href="/categories">
          Kembali ke kategori
        </Link>
      </section>
    );
  }

  const category = result.data;
  if (!category) notFound();

  return (
    <section className="mx-auto w-[calc(100%-2rem)] max-w-content py-10 md:w-[calc(100%-4rem)] md:py-16 xl:w-[calc(100%-5rem)]">
      <nav aria-label="Breadcrumb" className="mb-8 flex flex-wrap items-center gap-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
        <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href="/">
          Beranda
        </Link>
        <span aria-hidden="true">/</span>
        <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href="/categories">
          Kategori
        </Link>
        <span aria-hidden="true">/</span>
        <span aria-current="page" className="font-semibold text-foreground dark:text-dark-foreground">
          {category.category.name}
        </span>
      </nav>

      <header className="mb-8 max-w-[720px] md:mb-10">
        <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
          Kategori
        </span>
        <h1 className="mt-3 break-words text-h1 font-bold leading-[1.08] tracking-[-0.05em] text-foreground dark:text-dark-foreground">
          {category.category.name}
        </h1>
        {category.category.description && (
          <p className="mt-4 text-body text-foreground-muted dark:text-dark-foreground-muted">
            {category.category.description}
          </p>
        )}
        {category.pagination && (
          <p className="mt-4 text-caption text-foreground-muted dark:text-dark-foreground-muted">
            {category.pagination.total_items} artikel
          </p>
        )}
      </header>

      <div className="mb-8 md:mb-10">
        <ArticleSearchForm
          action={`/categories/${encodeURIComponent(slug)}`}
          defaultQuery={query}
        />
      </div>
      <ArticleGrid
        articles={category.articles}
        emptyMessage={query ? "Coba kata kunci lain untuk kategori ini." : "Artikel kategori ini akan tampil setelah diterbitkan."}
        emptyTitle={query ? "Tidak ada artikel yang cocok" : "Belum ada artikel di kategori ini"}
      />
      <Pagination
        action={`/categories/${encodeURIComponent(slug)}`}
        currentPage={currentPage}
        pagination={category.pagination}
        query={query}
      />
    </section>
  );
}
