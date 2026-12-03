import type { Article } from "@/types/content";
import { ArticleCard } from "@/components/articles/article-card";

type Props = {
  articles: Article[];
  emptyTitle?: string;
  emptyMessage?: string;
};

export function ArticleGrid({
  articles,
  emptyTitle = "Belum ada artikel",
  emptyMessage = "Belum ada artikel yang diterbitkan untuk pilihan ini.",
}: Props) {
  if (!articles.length) {
    return (
      <div className="grid justify-items-center rounded-card border border-dashed border-border px-6 py-16 text-center dark:border-dark-border">
        <span aria-hidden="true" className="text-[30px] text-secondary">✳</span>
        <h2 className="mt-2 text-h3 font-bold text-foreground dark:text-dark-foreground">
          {emptyTitle}
        </h2>
        <p className="mt-2 max-w-[480px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
          {emptyMessage}
        </p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 xl:gap-6">
      {articles.map((article) => (
        <ArticleCard article={article} key={article.id} />
      ))}
    </div>
  );
}
