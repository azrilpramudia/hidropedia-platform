"use client";

import { useEffect } from "react";
import Link from "next/link";

type Props = {
  error: Error & { digest?: string };
  reset: () => void;
};

export default function ErrorPage({ error, reset }: Props) {
  useEffect(() => {
    console.error("Public page rendering failed.", error);
  }, [error]);

  return (
    <section
      aria-labelledby="error-title"
      className="mx-auto grid min-h-[50vh] w-[calc(100%-2rem)] max-w-content content-center justify-items-center py-16 text-center md:w-[calc(100%-4rem)]"
    >
      <span aria-hidden="true" className="text-4xl text-danger">!</span>
      <h1
        className="mt-4 text-h2 font-bold text-foreground dark:text-dark-foreground"
        id="error-title"
      >
        Halaman belum dapat ditampilkan
      </h1>
      <p className="mt-3 max-w-[520px] text-sm text-foreground-muted dark:text-dark-foreground-muted">
        Terjadi kendala saat memuat halaman. Coba lagi atau kembali ke beranda.
      </p>
      <div className="mt-6 flex w-full flex-col justify-center gap-3 sm:w-auto sm:flex-row">
        <button
          className="inline-flex min-h-11 items-center justify-center rounded-button bg-primary px-5 py-3 text-sm font-semibold text-white hover:bg-primary-hover focus-visible:outline-3 focus-visible:outline-accent dark:bg-dark-primary dark:text-dark-background dark:hover:bg-dark-primary-hover"
          onClick={reset}
          type="button"
        >
          Coba lagi
        </button>
        <Link
          className="inline-flex min-h-11 items-center justify-center rounded-button border border-border px-5 py-3 text-sm font-semibold text-foreground no-underline hover:border-primary hover:text-primary dark:border-dark-border dark:text-dark-foreground dark:hover:border-dark-primary dark:hover:text-dark-primary"
          href="/"
        >
          Kembali ke beranda
        </Link>
      </div>
    </section>
  );
}
