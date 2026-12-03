import Link from "next/link";

const footerLinkClass =
  "text-xs text-foreground-muted no-underline hover:text-primary dark:text-dark-foreground-muted dark:hover:text-dark-primary";

export function SiteFooter() {
  return (
    <footer className="mt-auto border-t border-border bg-surface dark:border-dark-border dark:bg-dark-surface">
      <div className="mx-auto grid w-[calc(100%-2rem)] max-w-content grid-cols-1 items-center gap-4 py-6 md:w-[calc(100%-4rem)] md:grid-cols-[minmax(14.375rem,1fr)_auto] md:gap-x-12 md:gap-y-4 md:py-8 xl:w-[calc(100%-5rem)]">
        <div>
          <Link className="text-lg font-bold text-primary no-underline dark:text-dark-primary" href="/">
            Hidropedia
          </Link>
          <p className="mt-1 max-w-[390px] text-xs text-foreground-muted dark:text-dark-foreground-muted">
            Ruang belajar pertanian modern yang mudah dipahami dan dekat dengan praktik.
          </p>
        </div>
        <nav aria-label="Navigasi footer" className="flex flex-wrap justify-start gap-x-5 gap-y-3 md:justify-end">
          <Link className={footerLinkClass} href="/articles">Artikel</Link>
          <Link className={footerLinkClass} href="/categories">Kategori</Link>
          <Link className={footerLinkClass} href="/about">Tentang</Link>
          <Link className={footerLinkClass} href="/contact">Kontak</Link>
        </nav>
        <p className="m-0 border-t border-border pt-3 text-xs text-foreground-muted dark:border-dark-border dark:text-dark-foreground-muted md:col-span-2">
          © {new Date().getFullYear()} Hidropedia
        </p>
      </div>
    </footer>
  );
}
