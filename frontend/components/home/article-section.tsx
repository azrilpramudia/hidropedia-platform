import Link from "next/link";
import type { Article } from "@/types/content";
import { ArticleCard } from "@/components/articles/article-card";

type Props = { articles: Article[]; hasLoadError: boolean };

export function ArticleSection({ articles, hasLoadError }: Props) {
  return (
    <section aria-labelledby="articles-title" className="bg-background py-12 dark:bg-dark-background md:py-16">
      <div className="mx-auto w-[calc(100%-2rem)] max-w-content md:w-[calc(100%-4rem)] xl:w-[calc(100%-5rem)]">
        <div className="mb-6 flex flex-col items-start gap-3 md:mb-8 md:flex-row md:items-end md:justify-between md:gap-6">
          <div>
            <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
              Artikel terbaru
            </span>
            <h2
              className="mt-2 max-w-[600px] text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground"
              id="articles-title"
            >
              Wawasan terbaru untuk kebunmu
            </h2>
          </div>
          <Link
            className="shrink-0 pb-1 text-sm font-semibold text-primary no-underline hover:underline hover:underline-offset-4 dark:text-dark-primary"
            href="/articles"
          >
            Lihat semua artikel <span aria-hidden="true">→</span>
          </Link>
        </div>
        {articles.length ? (
          <div
            className={`grid grid-cols-1 items-start gap-4 md:grid-cols-[1.15fr_0.85fr] md:gap-8 ${articles.length === 1 ? "md:grid-cols-1" : ""}`}
          >
            {articles.map((article, index) => (
              <ArticleCard
                article={article}
                featured={index === 0}
                key={article.id}
                wide={articles.length === 1}
              />
            ))}
          </div>
        ) : (
          <div className="grid justify-items-center rounded-card border border-dashed border-border px-6 py-16 text-center dark:border-dark-border">
            <span aria-hidden="true" className="text-[30px] text-secondary">✳</span>
            <h3 className="mt-2 text-h3 font-bold text-foreground dark:text-dark-foreground">
              {hasLoadError ? "Artikel belum dapat dimuat" : "Ruang untuk pengetahuan baru"}
            </h3>
            <p className="mt-2 max-w-[480px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
              {hasLoadError
                ? "Koneksi ke layanan artikel sedang bermasalah. Silakan coba kembali beberapa saat lagi."
                : "Belum ada artikel yang diterbitkan. Bacaan baru akan tampil di sini."}
            </p>
          </div>
        )}
        {hasLoadError && articles.length > 0 && (
          <p className="mt-4 text-center text-sm text-foreground-muted dark:text-dark-foreground-muted">
            Sebagian konten belum dapat dimuat. Silakan coba kembali beberapa saat lagi.
          </p>
        )}
      </div>
    </section>
  );
}
