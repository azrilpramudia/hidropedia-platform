import Link from "next/link";
import { ThemeToggle } from "@/components/layout/theme-toggle";

const navigation = [
  { href: "/articles", label: "Artikel" },
  { href: "/categories", label: "Kategori" },
  { href: "/about", label: "Tentang" },
];

const linkClass =
  "text-sm font-semibold text-foreground-muted no-underline transition-colors hover:text-primary dark:text-dark-foreground-muted dark:hover:text-dark-primary";
const mobileLinkClass =
  "rounded-input px-3 py-2 text-sm font-semibold text-foreground no-underline hover:bg-surface-muted hover:text-primary dark:text-dark-foreground dark:hover:bg-dark-surface-muted dark:hover:text-dark-primary";

function NavigationLinks({ mobile = false }: { mobile?: boolean }) {
  return (
    <>
      {navigation.map((item) => (
        <Link
          className={mobile ? mobileLinkClass : linkClass}
          href={item.href}
          key={item.href}
        >
          {item.label}
        </Link>
      ))}
      <Link
        className={
          mobile
            ? mobileLinkClass
            : `${linkClass} text-primary dark:text-dark-primary`
        }
        href="/contact"
      >
        Kontak
      </Link>
    </>
  );
}

export function SiteHeader() {
  return (
    <header className="relative z-10 border-b border-border bg-surface/95 dark:border-dark-border dark:bg-dark-surface/95">
      <div className="mx-auto flex min-h-header w-[calc(100%-2rem)] max-w-content items-center justify-between gap-2 md:w-[calc(100%-4rem)] md:gap-8 xl:w-[calc(100%-5rem)]">
        <Link
          aria-label="Hidropedia, beranda"
          className="inline-flex shrink-0 items-center gap-2 text-primary no-underline dark:text-dark-primary"
          href="/"
        >
          <span aria-hidden="true" className="inline-flex size-[34px]">
            <svg viewBox="0 0 32 32" fill="none">
              <path
                d="M24.9 5.5c-8.5.2-14.1 2.7-16.8 7.7-2.2 4.1-.4 8.7 3.4 9.6 5.3 1.3 10.9-4.3 13.4-17.3Z"
                fill="currentColor"
              />
              <path d="M7 27c3.3-6.2 7.7-10.2 14-13" stroke="white" strokeWidth="1.7" />
            </svg>
          </span>
          <span className="text-lg font-bold tracking-[-0.06em] md:text-[21px]">
            Hidro<span className="font-medium text-foreground dark:text-dark-foreground">pedia</span>
          </span>
        </Link>

        <div className="flex shrink-0 items-center gap-2 md:gap-6">
          <nav aria-label="Navigasi utama" className="hidden items-center gap-6 md:flex">
            <Link className={linkClass} href="/">Beranda</Link>
            <NavigationLinks />
          </nav>
          <ThemeToggle />

          <details className="group relative md:hidden">
            <summary className="flex size-11 cursor-pointer list-none items-center justify-center rounded-input text-primary outline-offset-4 focus-visible:outline-3 focus-visible:outline-accent dark:text-dark-primary [&::-webkit-details-marker]:hidden">
              <svg aria-hidden="true" className="size-6" fill="none" viewBox="0 0 24 24">
                <path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" strokeLinecap="round" strokeWidth="1.8" />
              </svg>
              <span className="sr-only">Buka navigasi</span>
            </summary>
            <nav
              aria-label="Navigasi utama"
              className="absolute right-0 top-[calc(100%+0.75rem)] grid min-w-[220px] gap-0.5 rounded-card border border-border bg-surface p-2 shadow-menu dark:border-dark-border dark:bg-dark-surface"
            >
              <Link className={mobileLinkClass} href="/">Beranda</Link>
              <NavigationLinks mobile />
            </nav>
          </details>
        </div>
      </div>
    </header>
  );
}
