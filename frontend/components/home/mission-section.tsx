import Link from "next/link";

export function MissionSection() {
  return (
    <section
      aria-labelledby="mission-title"
      className="bg-surface-muted py-12 dark:bg-dark-surface-muted md:py-16"
    >
      <div className="mx-auto grid w-[calc(100%-2rem)] grid-cols-1 items-center gap-4 md:w-[calc(100%-4rem)] md:grid-cols-[70px_minmax(0,1fr)] md:gap-6 xl:w-[calc(100%-5rem)] xl:max-w-content xl:grid-cols-[100px_minmax(0,1fr)_auto]">
        <span
          aria-hidden="true"
          className="hidden text-[84px] font-bold leading-none tracking-[-0.1em] text-primary/15 md:block dark:text-dark-primary/15"
        >
          H.
        </span>
        <div>
          <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
            Tentang Hidropedia
          </span>
          <h2
            className="mt-2 max-w-[600px] text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground"
            id="mission-title"
          >
            Belajar bertani seharusnya terasa mungkin.
          </h2>
          <p className="mt-3 max-w-[620px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
            Kami merangkum pengetahuan pertanian modern menjadi bacaan yang
            jelas, praktis, dan bisa dimulai dari langkah kecil.
          </p>
        </div>
        <Link
          className="inline-flex w-fit items-center gap-2 rounded-button border border-primary px-4 py-3 text-sm font-semibold text-primary no-underline hover:bg-primary hover:text-white dark:border-dark-primary dark:text-dark-primary dark:hover:bg-dark-primary dark:hover:text-dark-background md:col-start-2 xl:col-auto"
          href="/about"
        >
          Kenali Hidropedia <span aria-hidden="true">→</span>
        </Link>
      </div>
    </section>
  );
}
