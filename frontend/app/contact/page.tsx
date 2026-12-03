import { ContactForm } from "@/components/contact/contact-form";
import { createPageMetadata } from "@/lib/seo/page-metadata";

export const metadata = createPageMetadata({
  title: "Kontak Hidropedia",
  description:
    "Kirim pertanyaan atau pesan kepada tim Hidropedia melalui formulir kontak.",
  canonical: "/contact",
});

export default function ContactPage() {
  return (
    <section className="mx-auto grid w-[calc(100%-2rem)] max-w-content gap-10 py-10 md:w-[calc(100%-4rem)] md:grid-cols-[0.7fr_1.3fr] md:gap-16 md:py-16 xl:w-[calc(100%-5rem)]">
      <header>
        <span className="text-caption font-bold uppercase tracking-[0.14em] text-secondary">
          Hubungi kami
        </span>
        <h1 className="mt-3 text-h1 font-bold leading-[1.08] tracking-[-0.05em] text-foreground dark:text-dark-foreground">
          Ada yang ingin ditanyakan?
        </h1>
        <p className="mt-5 text-body leading-[1.7] text-foreground-muted dark:text-dark-foreground-muted">
          Kirim pesan kepada tim Hidropedia. Pertanyaan dan masukanmu membantu
          kami memahami kebutuhan pembaca.
        </p>
        <div className="mt-8 rounded-card bg-surface-muted p-5 dark:bg-dark-surface-muted">
          <h2 className="text-sm font-bold text-foreground dark:text-dark-foreground">
            Sebelum mengirim
          </h2>
          <p className="mt-2 text-sm leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
            Sertakan konteks yang cukup agar pesan mudah dipahami. Hindari
            mengirimkan kata sandi atau informasi pribadi yang sensitif.
          </p>
        </div>
      </header>

      <div className="rounded-card border border-border bg-surface p-5 dark:border-dark-border dark:bg-dark-surface md:p-8">
        <ContactForm />
      </div>
    </section>
  );
}
