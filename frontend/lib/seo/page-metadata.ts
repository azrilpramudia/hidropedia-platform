import type { Metadata } from "next";

type PageMetadataOptions = {
  title: string;
  description: string;
  canonical: string;
  noIndex?: boolean;
};

export function createPageMetadata({
  title,
  description,
  canonical,
  noIndex = false,
}: PageMetadataOptions): Metadata {
  const socialTitle = `${title} | Hidropedia`;

  return {
    title,
    description,
    alternates: { canonical },
    openGraph: {
      title: socialTitle,
      description,
      url: canonical,
      siteName: "Hidropedia",
      locale: "id_ID",
      type: "website",
    },
    twitter: {
      card: "summary",
      title: socialTitle,
      description,
    },
    ...(noIndex ? { robots: { index: false, follow: true } } : {}),
  };
}
