import Image from "next/image";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { RelatedArticles } from "@/components/articles/related-articles";
import { getPublicArticle, getPublicArticles } from "@/lib/api/public-content";
import { formatDate } from "@/lib/format-date";
import { createPageMetadata } from "@/lib/seo/page-metadata";

type Props = { params: Promise<{ slug: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const result = await getPublicArticle(slug);
  const article = result.data;
  if (!article) {
    return createPageMetadata({
      title: result.unavailable
        ? "Artikel tidak dapat dimuat"
        : "Artikel tidak ditemukan",
      description: "Artikel ini belum tersedia di Hidropedia.",
      canonical: `/articles/${encodeURIComponent(slug)}`,
      noIndex: true,
    });
  }

  const title = article.seo_title || article.title;
  const description =
    article.seo_description ||
    article.excerpt ||
    `Baca panduan ${article.title} di Hidropedia.`;
  const canonical = `/articles/${encodeURIComponent(article.slug)}`;
  const image = article.cover_image?.url
    ? [{ url: article.cover_image.url, alt: article.cover_image.alt_text ?? article.title }]
    : undefined;

  return {
    ...createPageMetadata({ title, description, canonical }),
    openGraph: {
      title: `${title} | Hidropedia`,
      description,
      url: canonical,
      siteName: "Hidropedia",
      locale: "id_ID",
      type: "article",
      publishedTime: article.published_at ?? undefined,
      modifiedTime: article.updated_at ?? undefined,
      authors: article.author ? [article.author.name] : undefined,
      tags: article.tags.map((tag) => tag.name),
      images: image,
    },
    twitter: {
      card: image ? "summary_large_image" : "summary",
      title: `${title} | Hidropedia`,
      description,
      images: image?.map((item) => item.url),
    },
  };
}

export default async function ArticleDetailsPage({ params }: Props) {
  const { slug } = await params;
  const result = await getPublicArticle(slug);
  if (result.notFound) notFound();

  if (result.unavailable) {
    return (
      <section className="mx-auto w-[calc(100%-2rem)] max-w-article py-16 text-center md:w-[calc(100%-4rem)] md:py-24">
        <h1 className="text-h2 font-bold text-foreground dark:text-dark-foreground">
          Artikel belum dapat dimuat
        </h1>
        <p className="mt-3 text-foreground-muted dark:text-dark-foreground-muted">
          Koneksi ke layanan artikel sedang bermasalah. Silakan coba kembali beberapa saat lagi.
        </p>
        <Link className="mt-6 inline-flex text-sm font-semibold text-primary dark:text-dark-primary" href="/articles">
          Kembali ke artikel
        </Link>
      </section>
    );
  }

  const article = result.data;
  if (!article) notFound();

  const relatedResult = article.category
    ? await getPublicArticles({ category: article.category.slug, pageSize: 4 })
    : null;
  const relatedArticles = (relatedResult?.data?.articles ?? [])
    .filter((related) => related.id !== article.id)
    .slice(0, 3);

  return (
    <article>
      <div className="mx-auto w-[calc(100%-2rem)] max-w-article pb-10 pt-8 md:w-[calc(100%-4rem)] md:pb-14 md:pt-12">
        <nav aria-label="Breadcrumb" className="mb-8 flex flex-wrap items-center gap-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
          <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href="/">
            Beranda
          </Link>
          <span aria-hidden="true">/</span>
          <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href="/articles">
            Artikel
          </Link>
          {article.category && (
            <>
              <span aria-hidden="true">/</span>
              <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href={`/categories/${article.category.slug}`}>
                {article.category.name}
              </Link>
            </>
          )}
        </nav>

        {article.category && (
          <Link
            className="text-caption font-bold uppercase tracking-[0.12em] text-secondary no-underline"
            href={`/categories/${article.category.slug}`}
          >
            {article.category.name}
          </Link>
        )}
        <h1 className="mt-3 break-words text-h1 font-bold leading-[1.08] tracking-[-0.05em] text-foreground md:text-display dark:text-dark-foreground">
          {article.title}
        </h1>
        {article.excerpt && (
          <p className="mt-5 text-body-large leading-[1.7] text-foreground-muted dark:text-dark-foreground-muted">
            {article.excerpt}
          </p>
        )}
        <div className="mt-6 flex flex-wrap items-center gap-x-4 gap-y-2 text-caption text-foreground-muted dark:text-dark-foreground-muted">
          {article.author && <span>{article.author.name}</span>}
          {article.published_at && (
            <time dateTime={article.published_at}>
              {formatDate(article.published_at)}
            </time>
          )}
          {article.updated_at && article.updated_at !== article.published_at && (
            <span>Diperbarui {formatDate(article.updated_at)}</span>
          )}
        </div>
      </div>

      {article.cover_image?.url && (
        <div className="relative mx-auto aspect-[1.8/1] w-full max-w-[1200px] overflow-hidden bg-surface-muted md:rounded-card dark:bg-dark-surface-muted">
          <Image
            alt={article.cover_image.alt_text ?? article.title}
            className="object-cover"
            fill
            priority
            sizes="(max-width: 1200px) 100vw, 1200px"
            src={article.cover_image.url}
            unoptimized
          />
        </div>
      )}

      <div className="mx-auto grid w-[calc(100%-2rem)] max-w-article grid-cols-1 gap-10 py-10 md:w-[calc(100%-4rem)] md:py-14">
        {article.tags.length > 0 && (
          <ul aria-label="Tag artikel" className="-mb-5 flex list-none flex-wrap gap-2 p-0">
            {article.tags.map((tag) => (
              <li key={tag.id ?? tag.slug}>
                <span className="rounded-full bg-surface-muted px-3 py-1.5 text-caption font-medium text-foreground-muted dark:bg-dark-surface-muted dark:text-dark-foreground-muted">
                  {tag.name}
                </span>
              </li>
            ))}
          </ul>
        )}
        {article.content ? (
          // Public API sanitizes article HTML before returning it.
          <div
            className="text-body leading-[1.8] text-foreground [&_a]:font-medium [&_a]:text-primary [&_a]:underline [&_blockquote]:my-6 [&_blockquote]:border-l-4 [&_blockquote]:border-secondary [&_blockquote]:pl-4 [&_h2]:mb-4 [&_h2]:mt-10 [&_h2]:text-h2 [&_h2]:font-bold [&_h3]:mb-3 [&_h3]:mt-8 [&_h3]:text-h3 [&_h3]:font-bold [&_img]:my-6 [&_img]:rounded-card [&_li]:my-2 [&_ol]:my-5 [&_ol]:list-decimal [&_ol]:pl-6 [&_p]:my-5 [&_strong]:font-bold [&_ul]:my-5 [&_ul]:list-disc [&_ul]:pl-6 dark:text-dark-foreground dark:[&_a]:text-dark-primary"
            dangerouslySetInnerHTML={{ __html: article.content }}
          />
        ) : (
          <p className="text-foreground-muted dark:text-dark-foreground-muted">
            Isi artikel belum tersedia.
          </p>
        )}
      </div>
      <RelatedArticles articles={relatedArticles} />
    </article>
  );
}
