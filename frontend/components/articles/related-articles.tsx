import type { Article } from "@/types/content";
import { ArticleGrid } from "@/components/articles/article-grid";

export function RelatedArticles({ articles }: { articles: Article[] }) {
  if (!articles.length) return null;

  return (
    <section aria-labelledby="related-heading" className="border-t border-border bg-surface py-12 dark:border-dark-border dark:bg-dark-surface md:py-16">
      <div className="mx-auto w-[calc(100%-2rem)] max-w-content md:w-[calc(100%-4rem)] xl:w-[calc(100%-5rem)]">
        <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
          Lanjutkan membaca
        </span>
        <h2 className="mt-2 text-h2 font-bold tracking-[-0.04em] text-foreground dark:text-dark-foreground" id="related-heading">
          Artikel terkait
        </h2>
        <div className="mt-6">
          <ArticleGrid articles={articles} />
        </div>
      </div>
    </section>
  );
}
