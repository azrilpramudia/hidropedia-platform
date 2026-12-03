"use client";

import { useState, type FormEvent } from "react";

type SubmissionState = "idle" | "submitting" | "success";
type ApiResponse = {
  data?: { accepted?: boolean };
  error?: { message?: string };
};

const fieldClass =
  "mt-2 w-full rounded-input border border-border bg-surface px-3 py-3 text-sm text-foreground outline-none placeholder:text-foreground-muted focus:border-primary focus:ring-2 focus:ring-primary/20 dark:border-dark-border dark:bg-dark-surface dark:text-dark-foreground dark:placeholder:text-dark-foreground-muted dark:focus:border-dark-primary";

function contactApiUrl() {
  const baseUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:5000/api/v1";
  return `${baseUrl.replace(/\/$/, "")}/contacts`;
}

export function ContactForm() {
  const [submission, setSubmission] = useState<SubmissionState>("idle");
  const [errorMessage, setErrorMessage] = useState("");

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    setSubmission("submitting");
    setErrorMessage("");

    const formData = new FormData(event.currentTarget);
    const payload = {
      name: String(formData.get("name") ?? "").trim(),
      email: String(formData.get("email") ?? "").trim(),
      subject: String(formData.get("subject") ?? "").trim(),
      message: String(formData.get("message") ?? "").trim(),
      website: String(formData.get("website") ?? ""),
    };

    try {
      const response = await fetch(contactApiUrl(), {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify(payload),
        signal: AbortSignal.timeout(12000),
      });
      const body = (await response.json().catch(() => null)) as ApiResponse | null;

      if (response.ok && body?.data?.accepted) {
        form.reset();
        setSubmission("success");
        return;
      }

      setSubmission("idle");
      setErrorMessage(
        response.status === 429
          ? "Terlalu banyak pesan dikirim. Silakan coba lagi beberapa saat nanti."
          : body?.error?.message ?? "Pesan belum berhasil dikirim. Periksa kembali isianmu lalu coba lagi.",
      );
    } catch {
      setSubmission("idle");
      setErrorMessage("Layanan kontak sedang tidak tersedia. Silakan coba kembali beberapa saat lagi.");
    }
  }

  return (
    <form className="grid gap-5" onSubmit={handleSubmit}>
      <div className="absolute -left-[10000px] top-auto h-px w-px overflow-hidden">
        <label className="sr-only" htmlFor="contact-website">Website</label>
        <input
          autoComplete="off"
          id="contact-website"
          name="website"
          tabIndex={-1}
          type="text"
        />
      </div>

      {submission === "success" && (
        <div aria-live="polite" className="rounded-input border border-success/30 bg-success/10 px-4 py-3 text-sm text-success" role="status">
          Pesan berhasil diterima. Terima kasih telah menghubungi Hidropedia.
        </div>
      )}
      {errorMessage && (
        <div className="rounded-input border border-danger/30 bg-danger/10 px-4 py-3 text-sm text-danger" role="alert">
          {errorMessage}
        </div>
      )}

      <div className="grid gap-5 sm:grid-cols-2">
        <div className="min-w-0">
          <label className="text-sm font-semibold text-foreground dark:text-dark-foreground" htmlFor="contact-name">
            Nama
          </label>
          <input autoComplete="name" className={fieldClass} id="contact-name" maxLength={120} name="name" required />
        </div>
        <div className="min-w-0">
          <label className="text-sm font-semibold text-foreground dark:text-dark-foreground" htmlFor="contact-email">
            Email
          </label>
          <input autoComplete="email" className={fieldClass} id="contact-email" maxLength={255} name="email" required type="email" />
        </div>
      </div>
      <div>
        <label className="text-sm font-semibold text-foreground dark:text-dark-foreground" htmlFor="contact-subject">
          Subjek
        </label>
        <input className={fieldClass} id="contact-subject" maxLength={180} name="subject" required />
      </div>
      <div>
        <label className="text-sm font-semibold text-foreground dark:text-dark-foreground" htmlFor="contact-message">
          Pesan
        </label>
        <textarea className={`${fieldClass} min-h-40 resize-y`} id="contact-message" maxLength={5000} name="message" required rows={6} />
        <p className="mt-2 text-caption text-foreground-muted dark:text-dark-foreground-muted">
          Maksimal 5.000 karakter. Jangan sertakan informasi yang bersifat sensitif.
        </p>
      </div>
      <p className="m-0 text-caption leading-relaxed text-foreground-muted dark:text-dark-foreground-muted">
        Pesan disimpan agar tim Hidropedia dapat meninjaunya.
      </p>
      <button
        className="inline-flex w-fit items-center justify-center gap-2 rounded-button bg-primary px-5 py-3 text-sm font-semibold text-white hover:bg-primary-hover focus-visible:outline-3 focus-visible:outline-accent disabled:cursor-wait disabled:opacity-60 dark:bg-dark-primary dark:text-dark-background dark:hover:bg-dark-primary-hover"
        disabled={submission === "submitting"}
        type="submit"
      >
        {submission === "submitting" ? "Mengirim..." : "Kirim pesan"}
      </button>
    </form>
  );
}
