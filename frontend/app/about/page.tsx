import Link from "next/link";
import { createPageMetadata } from "@/lib/seo/page-metadata";

export const metadata = createPageMetadata({
  title: "Tentang Hidropedia",
  description:
    "Kenali tujuan, cakupan topik, dan prinsip editorial Hidropedia sebagai platform edukasi pertanian modern.",
  canonical: "/about",
});

const topics = [
  "Hidroponik",
  "Akuaponik",
  "Urban farming",
  "Smart farming",
  "Budidaya tanaman",
  "Nutrisi dan media tanam",
  "Teknologi pertanian",
  "Pertanian berkelanjutan",
];

const audiences = [
  {
    number: "01",
    title: "Masyarakat umum",
    description: "Untuk siapa pun yang ingin mengenal cara bertani modern.",
  },
  {
    number: "02",
    title: "Pelajar dan mahasiswa",
    description: "Bahan belajar untuk memahami konsep dan praktik pertanian.",
  },
  {
    number: "03",
    title: "Petani dan praktisi",
    description: "Referensi untuk mengeksplorasi metode dan teknologi budidaya.",
  },
];

const principles = [
  {
    number: "01",
    title: "Jelas dan terstruktur",
    description:
      "Materi disusun agar pembaca dapat mengikuti konsep dari dasar menuju penerapan.",
  },
  {
    number: "02",
    title: "Dekat dengan praktik",
    description:
      "Penjelasan menghubungkan gagasan pertanian dengan situasi dan kebutuhan nyata.",
  },
  {
    number: "03",
    title: "Mengutamakan konteks",
    description:
      "Informasi teknis yang berdampak pada keselamatan atau hasil produksi perlu menyertakan sumber, konteks, dan tanggal pembaruan.",
  },
];

export default function AboutPage() {
  return (
    <>
      <section className="bg-surface-muted dark:bg-dark-surface-muted">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-content py-12 md:w-[calc(100%-4rem)] md:py-20 xl:w-[calc(100%-5rem)]">
          <nav aria-label="Breadcrumb" className="mb-8 flex items-center gap-2 text-sm text-foreground-muted dark:text-dark-foreground-muted">
            <Link className="no-underline hover:text-primary dark:hover:text-dark-primary" href="/">
              Beranda
            </Link>
            <span aria-hidden="true">/</span>
            <span aria-current="page" className="font-semibold text-foreground dark:text-dark-foreground">
              Tentang
            </span>
          </nav>
          <div className="grid items-end gap-8 md:grid-cols-[minmax(0,1.3fr)_minmax(220px,0.7fr)] md:gap-12">
            <div>
              <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
                Tentang Hidropedia
              </span>
              <h1 className="mt-4 max-w-[780px] text-h1 font-bold leading-[1.08] tracking-[-0.055em] text-foreground md:text-display dark:text-dark-foreground">
                Pengetahuan pertanian modern, untuk siapa saja.
              </h1>
              <p className="mt-6 max-w-[680px] text-body-large leading-[1.7] text-foreground-muted dark:text-dark-foreground-muted">
                Hidropedia adalah platform edukasi yang membantu masyarakat
                belajar tentang pertanian modern melalui materi yang terstruktur
                dan mudah dipahami.
              </p>
            </div>
            <div aria-hidden="true" className="hidden justify-self-end md:block">
              <div className="grid size-44 place-items-center rounded-full bg-surface text-primary ring-1 ring-border dark:bg-dark-surface dark:text-dark-primary dark:ring-dark-border">
                <svg className="size-24" fill="none" viewBox="0 0 96 96">
                  <path d="M73 17C47 18 30 26 22 42c-7 14-1 29 12 32 17 4 33-14 39-57Z" fill="currentColor" />
                  <path d="M22 79c11-21 25-34 47-45" stroke="var(--color-surface)" strokeLinecap="round" strokeWidth="5" />
                  <path d="M48 53c-1-10-7-16-17-18m28-3c-1-8 2-14 9-19" stroke="var(--color-surface)" strokeLinecap="round" strokeWidth="4" />
                </svg>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="mission-heading" className="mx-auto grid w-[calc(100%-2rem)] max-w-content gap-8 py-12 md:w-[calc(100%-4rem)] md:grid-cols-[0.7fr_1.3fr] md:gap-16 md:py-20 xl:w-[calc(100%-5rem)]">
        <div>
          <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
            Visi kami
          </span>
          <h2 className="mt-3 text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground">
            Membuka akses belajar pertanian.
          </h2>
        </div>
        <div className="border-l-2 border-primary pl-5 dark:border-dark-primary md:pl-8">
          <p className="m-0 text-xl font-medium leading-relaxed text-foreground md:text-2xl dark:text-dark-foreground">
            Menjadi sumber pengetahuan yang mudah diakses untuk mempelajari
            pertanian modern.
          </p>
          <p className="mt-5 max-w-[680px] text-body leading-[1.7] text-foreground-muted dark:text-dark-foreground-muted">
            Kami ingin membantu pembaca memahami konsep pertanian dengan lebih
            terarah, menemukan materi berdasarkan topik, dan mengenal teknologi
            serta praktik budidaya yang terus berkembang.
          </p>
        </div>
      </section>

      <section aria-labelledby="topics-heading" className="bg-surface py-12 dark:bg-dark-surface md:py-16">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-content md:w-[calc(100%-4rem)] xl:w-[calc(100%-5rem)]">
          <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
            Cakupan belajar
          </span>
          <div className="mt-3 grid gap-6 md:grid-cols-[0.8fr_1.2fr] md:gap-12">
            <h2 className="m-0 text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground" id="topics-heading">
              Banyak cara untuk menumbuhkan pengetahuan.
            </h2>
            <div>
              <p className="mt-0 text-body leading-[1.7] text-foreground-muted dark:text-dark-foreground-muted">
                Materi Hidropedia mencakup metode budidaya, teknologi, dan
                praktik berkelanjutan. Topik berkembang seiring kebutuhan
                pembaca dan pengetahuan yang tersedia.
              </p>
              <ul className="mt-6 flex list-none flex-wrap gap-2 p-0">
                {topics.map((topic) => (
                  <li
                    className="rounded-full border border-border bg-background px-3 py-2 text-sm font-medium text-foreground dark:border-dark-border dark:bg-dark-background dark:text-dark-foreground"
                    key={topic}
                  >
                    {topic}
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="audience-heading" className="mx-auto w-[calc(100%-2rem)] max-w-content py-12 md:w-[calc(100%-4rem)] md:py-20 xl:w-[calc(100%-5rem)]">
        <div className="max-w-[650px]">
          <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
            Untuk siapa
          </span>
          <h2 className="mt-3 text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground" id="audience-heading">
            Ruang belajar untuk berbagai pengalaman.
          </h2>
        </div>
        <ul className="mt-8 grid list-none grid-cols-1 gap-4 p-0 md:grid-cols-3">
          {audiences.map((audience) => (
            <li className="rounded-card border border-border bg-surface p-5 dark:border-dark-border dark:bg-dark-surface" key={audience.number}>
              <span className="text-caption font-bold tracking-[0.1em] text-secondary">
                {audience.number}
              </span>
              <h3 className="mt-8 text-h3 font-bold tracking-[-0.03em] text-foreground dark:text-dark-foreground">
                {audience.title}
              </h3>
              <p className="mt-2 text-sm leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
                {audience.description}
              </p>
            </li>
          ))}
        </ul>
      </section>

      <section aria-labelledby="principles-heading" className="bg-surface-muted py-12 dark:bg-dark-surface-muted md:py-16">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-content md:w-[calc(100%-4rem)] xl:w-[calc(100%-5rem)]">
          <div className="max-w-[700px]">
            <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
              Prinsip editorial
            </span>
            <h2 className="mt-3 text-h3 font-bold leading-tight tracking-[-0.04em] text-foreground md:text-h2 dark:text-dark-foreground" id="principles-heading">
              Informasi yang jelas perlu disertai konteks.
            </h2>
          </div>
          <ol className="mt-8 grid list-none grid-cols-1 gap-4 p-0 md:grid-cols-3">
            {principles.map((principle) => (
              <li className="border-t border-border pt-4 dark:border-dark-border" key={principle.number}>
                <span className="text-caption font-bold tracking-[0.1em] text-secondary">
                  {principle.number}
                </span>
                <h3 className="mt-4 text-xl font-bold tracking-[-0.03em] text-foreground dark:text-dark-foreground">
                  {principle.title}
                </h3>
                <p className="mt-2 text-sm leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
                  {principle.description}
                </p>
              </li>
            ))}
          </ol>
        </div>
      </section>

      <section className="mx-auto w-[calc(100%-2rem)] max-w-content py-12 md:w-[calc(100%-4rem)] md:py-16 xl:w-[calc(100%-5rem)]">
        <div className="flex flex-col items-start justify-between gap-6 rounded-card bg-primary p-6 text-white md:flex-row md:items-center md:p-10 dark:bg-dark-primary dark:text-dark-background">
          <div>
            <span className="text-caption font-bold uppercase tracking-[0.14em] text-white/75 dark:text-dark-background/75">
              Mulai menjelajah
            </span>
            <h2 className="mt-2 text-h3 font-bold leading-tight tracking-[-0.04em] md:text-h2">
              Setiap pengetahuan bisa menjadi awal.
            </h2>
            <p className="mt-3 max-w-[560px] text-sm leading-relaxed text-white/85 dark:text-dark-background/85">
              Kunjungi beranda untuk menemukan kategori dan bacaan yang tersedia.
            </p>
          </div>
          <Link
            className="inline-flex shrink-0 items-center gap-2 rounded-button bg-white px-4 py-3 text-sm font-semibold text-primary no-underline hover:bg-surface-muted dark:bg-dark-surface dark:text-dark-primary dark:hover:bg-dark-surface-muted"
            href="/#topics-title"
          >
            Jelajahi Hidropedia <span aria-hidden="true">→</span>
          </Link>
        </div>
      </section>
    </>
  );
}
