import Link from "next/link";

function HydroponicIllustration() {
  return (
    <svg
      aria-hidden="true"
      className="h-auto w-full max-w-[520px]"
      fill="none"
      viewBox="0 0 520 410"
    >
      <circle cx="270" cy="204" r="176" fill="#E7F1E5" />
      <circle cx="270" cy="204" r="137" fill="#F4F7EE" />
      <path d="M131 322h278" stroke="#166534" strokeLinecap="round" strokeWidth="8" />
      <path d="M160 284h220v30H160z" fill="#fff" stroke="#C9D9C7" strokeWidth="4" />
      <path d="M182 280c4-20 14-33 30-39m25 39c0-23 10-39 29-49m26 49c0-18 9-31 24-38m23 38c1-21 11-35 29-43" stroke="#15803D" strokeLinecap="round" strokeWidth="7" />
      <path d="M207 244c-18-3-27-15-27-31 18 0 29 10 31 27m39-15c-18-5-25-18-21-35 17 4 26 16 24 32m38 4c-15-10-18-24-10-39 15 8 21 22 14 37m43-8c-15-7-21-20-15-36 16 6 23 19 19 34" fill="#65A872" stroke="#15803D" strokeLinejoin="round" strokeWidth="3" />
      <path d="M180 282v-14m56 14v-18m59 18v-14m50 14v-17" stroke="#A9C5A5" strokeLinecap="round" strokeWidth="4" />
      <path d="M220 315v28m100-28v28" stroke="#8EAF89" strokeLinecap="round" strokeWidth="7" />
      <path d="M204 346h133" stroke="#166534" strokeLinecap="round" strokeWidth="8" />
      <path d="M365 115c14-17 34-22 57-14-6 23-21 36-44 37m-9-23c-2 20 4 35 19 45" stroke="#84CC16" strokeLinecap="round" strokeWidth="5" />
      <path d="M130 170c-9-13-7-26 5-39 13 12 16 25 8 39m-4-20v39" stroke="#15803D" strokeLinecap="round" strokeLinejoin="round" strokeWidth="5" />
      <circle cx="361" cy="276" r="6" fill="#84CC16" />
      <circle cx="146" cy="245" r="5" fill="#84CC16" />
    </svg>
  );
}

export function HomeHero() {
  return (
    <section
      aria-labelledby="home-title"
      className="overflow-hidden bg-background dark:bg-dark-background"
    >
      <div className="mx-auto grid min-h-[550px] w-[calc(100%-2rem)] max-w-content grid-cols-1 items-center gap-2 py-8 md:w-[calc(100%-4rem)] md:grid-cols-2 md:gap-4 md:py-12 xl:w-[calc(100%-5rem)]">
        <div className="relative z-[1] py-4 md:py-8">
          <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
            Belajar · Bertumbuh · Berbagi
          </span>
          <h1
            className="mt-4 max-w-[650px] text-h1 font-bold tracking-[-0.055em] text-foreground md:text-display dark:text-dark-foreground"
            id="home-title"
          >
            Pertanian modern, dimulai dari pengetahuan.
          </h1>
          <p className="mt-6 max-w-[510px] text-body leading-[1.7] text-foreground-muted md:text-body-large dark:text-dark-foreground-muted">
            Temukan panduan praktis tentang hidroponik dan cara bertanam yang
            lebih baik. Pengetahuan yang berguna, untuk kebun di mana saja.
          </p>
          <div className="mt-8 flex flex-wrap items-center gap-4">
            <Link
              className="inline-flex items-center gap-3 rounded-button border border-primary bg-primary px-4 py-3 text-sm font-semibold text-white no-underline transition-colors hover:border-primary-hover hover:bg-primary-hover dark:border-dark-primary dark:bg-dark-primary dark:text-dark-background dark:hover:border-dark-primary-hover dark:hover:bg-dark-primary-hover"
              href="/articles"
            >
              Jelajahi artikel <span aria-hidden="true" className="text-base">↗</span>
            </Link>
            <Link
              className="rounded-button px-3 py-3 text-sm font-semibold text-primary no-underline hover:underline hover:underline-offset-4 dark:text-dark-primary"
              href="/categories"
            >
              Lihat topik
            </Link>
          </div>
          <div className="mt-8 flex items-center gap-2 text-caption text-foreground-muted dark:text-dark-foreground-muted">
            <span aria-hidden="true" className="text-base text-secondary">✳</span>
            Materi belajar yang mudah dipahami dan dekat dengan praktik.
          </div>
        </div>
        <div className="relative grid min-h-[250px] place-items-center md:min-h-[340px]">
          <HydroponicIllustration />
          <div className="absolute bottom-0 right-2 flex items-center gap-2 rounded-full border border-border bg-surface px-3 py-2 text-caption text-foreground shadow-lg dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground md:bottom-4">
            <span aria-hidden="true" className="size-2 rounded-full bg-secondary" />
            Tumbuh dengan ilmu
          </div>
        </div>
      </div>
    </section>
  );
}
