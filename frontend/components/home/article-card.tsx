import Image from "next/image";
import Link from "next/link";
import type { Article } from "@/types/content";

function formatDate(value: string | null) {
  if (!value) return "Artikel terbaru";
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? "Artikel terbaru"
    : new Intl.DateTimeFormat("id-ID", { dateStyle: "medium" }).format(date);
}

type Props = { article: Article; featured?: boolean; wide?: boolean };

export function ArticleCard({ article, featured = false, wide = false }: Props) {
  const articleClasses = [
    "overflow-hidden rounded-card border border-border bg-surface dark:border-dark-border dark:bg-dark-surface",
    featured ? "md:row-span-2" : "",
    wide ? "md:grid md:grid-cols-[1.15fr_0.85fr] md:items-center" : "",
  ]
    .filter(Boolean)
    .join(" ");

  const imageClasses = [
    "relative block aspect-[1.7/1] overflow-hidden bg-surface-muted no-underline dark:bg-dark-surface-muted",
    featured ? "md:aspect-[1.55/1]" : "md:aspect-[2/1]",
    wide ? "md:aspect-auto md:h-full md:min-h-[260px]" : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <article className={articleClasses}>
      <Link
        aria-label={`Baca artikel: ${article.title}`}
        className={imageClasses}
        href={`/articles/${article.slug}`}
      >
        {article.cover_image?.url ? (
          <Image
            alt={article.cover_image.alt_text ?? article.title}
            className="object-cover transition-transform duration-300 motion-reduce:transition-none hover:scale-[1.025]"
            fill
            sizes={featured ? "(max-width: 700px) 100vw, 55vw" : "(max-width: 700px) 100vw, 30vw"}
            src={article.cover_image.url}
            unoptimized
          />
        ) : (
          <span className="grid h-full w-full content-center justify-items-center gap-2 bg-[radial-gradient(circle_at_72%_30%,#e0ebd9_0,transparent_36%),linear-gradient(135deg,#eef3e9,#e4eee3)] text-caption uppercase tracking-[0.08em] text-primary dark:bg-dark-surface-muted dark:text-dark-primary">
            <span aria-hidden="true" className="text-[46px] leading-none">✳</span>
            Hidropedia
          </span>
        )}
        {article.category && (
          <span className="absolute left-3 top-3 rounded-full bg-surface px-2 py-1 text-[11px] font-semibold text-primary dark:bg-dark-surface dark:text-dark-primary">
            {article.category.name}
          </span>
        )}
      </Link>
      <div className={`p-4 ${wide ? "md:p-8" : ""}`}>
        <time
          className="text-caption text-foreground-muted dark:text-dark-foreground-muted"
          dateTime={article.published_at ?? undefined}
        >
          {formatDate(article.published_at)}
        </time>
        <h3 className={`mt-2 text-body-large font-bold leading-tight tracking-[-0.03em] text-foreground dark:text-dark-foreground ${featured ? "md:text-h3" : ""}`}>
          <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href={`/articles/${article.slug}`}>
            {article.title}
          </Link>
        </h3>
        {article.excerpt && (
          <p className="mt-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
            {article.excerpt}
          </p>
        )}
        <Link
          className="mt-4 inline-flex items-center gap-2 text-caption font-semibold text-primary no-underline hover:gap-3 dark:text-dark-primary"
          href={`/articles/${article.slug}`}
        >
          Baca artikel <span aria-hidden="true">→</span>
        </Link>
      </div>
    </article>
  );
}
