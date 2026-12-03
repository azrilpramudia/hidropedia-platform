type Props = {
  action?: string;
  category?: string;
  defaultQuery?: string;
  label?: string;
};

export function ArticleSearchForm({
  action = "/articles",
  category,
  defaultQuery = "",
  label = "Cari artikel",
}: Props) {
  return (
    <form action={action} className="w-full max-w-[560px]" role="search">
      {category && <input name="category" type="hidden" value={category} />}
      <label className="sr-only" htmlFor="article-search">
        {label}
      </label>
      <div className="flex rounded-button border border-border bg-surface p-1 focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/20 dark:border-dark-border dark:bg-dark-surface dark:focus-within:border-dark-primary">
        <input
          autoComplete="off"
          className="min-w-0 flex-1 rounded-input bg-transparent px-3 py-2 text-sm text-foreground outline-none placeholder:text-foreground-muted dark:text-dark-foreground dark:placeholder:text-dark-foreground-muted"
          defaultValue={defaultQuery}
          id="article-search"
          maxLength={120}
          name="q"
          placeholder="Cari topik atau panduan..."
          type="search"
        />
        <button
          aria-label="Cari artikel"
          className="inline-flex shrink-0 items-center gap-2 rounded-input bg-primary px-3 py-2 text-sm font-semibold text-white hover:bg-primary-hover focus-visible:outline-3 focus-visible:outline-accent dark:bg-dark-primary dark:text-dark-background dark:hover:bg-dark-primary-hover"
          type="submit"
        >
          <svg aria-hidden="true" className="size-4" fill="none" viewBox="0 0 20 20">
            <circle cx="8.8" cy="8.8" r="5.8" stroke="currentColor" strokeWidth="1.7" />
            <path d="m13 13 4 4" stroke="currentColor" strokeLinecap="round" strokeWidth="1.7" />
          </svg>
          <span className="hidden sm:inline">Cari</span>
        </button>
      </div>
    </form>
  );
}
