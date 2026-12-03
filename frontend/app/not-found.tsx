import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Halaman tidak ditemukan",
  description: "Halaman yang kamu cari tidak tersedia di Hidropedia.",
  robots: { index: false, follow: true },
};

export default function NotFound() {
  return (
    <section
      aria-labelledby="not-found-title"
      className="mx-auto grid min-h-[50vh] w-[calc(100%-2rem)] max-w-content content-center justify-items-center py-16 text-center md:w-[calc(100%-4rem)]"
    >
      <span aria-hidden="true" className="text-caption font-bold tracking-[0.14em] text-secondary">
        404
      </span>
      <h1
        className="mt-3 text-h2 font-bold text-foreground dark:text-dark-foreground"
        id="not-found-title"
      >
        Halaman tidak ditemukan
      </h1>
      <p className="mt-3 max-w-[520px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
        Tautan mungkin sudah berubah atau halaman yang kamu cari belum tersedia.
      </p>
      <Link
        className="mt-6 inline-flex min-h-11 items-center justify-center rounded-button bg-primary px-5 py-3 text-sm font-semibold text-white no-underline hover:bg-primary-hover focus-visible:outline-3 focus-visible:outline-accent dark:bg-dark-primary dark:text-dark-background dark:hover:bg-dark-primary-hover"
        href="/"
      >
        Kembali ke beranda
      </Link>
    </section>
  );
}
