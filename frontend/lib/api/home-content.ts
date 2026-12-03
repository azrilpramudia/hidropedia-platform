import type { Article, Category, HomeContent } from "@/types/content";

type Envelope<T> = { data?: T };
type ArticleList = { data?: Article[] };

function apiBaseUrl() {
  const baseUrl =
    process.env.INTERNAL_API_URL ??
    process.env.NEXT_PUBLIC_API_URL ??
    "http://localhost:5000/api/v1";
  return baseUrl.replace(/\/$/, "");
}

async function getData<T>(path: string): Promise<T | null> {
  try {
    const response = await fetch(`${apiBaseUrl()}${path}`, {
      cache: "no-store",
      signal: AbortSignal.timeout(3500),
    });
    if (!response.ok) return null;

    const envelope = (await response.json()) as Envelope<T>;
    return envelope.data ?? null;
  } catch {
    return null;
  }
}

async function getArticles() {
  try {
    const response = await fetch(
      `${apiBaseUrl()}/articles?page=1&page_size=4&sort=newest`,
      { cache: "no-store", signal: AbortSignal.timeout(3500) },
    );
    if (!response.ok) return null;

    const envelope = (await response.json()) as ArticleList;
    return Array.isArray(envelope.data) ? envelope.data : null;
  } catch {
    return null;
  }
}

export async function getHomeContent(): Promise<HomeContent> {
  const [articles, categories] = await Promise.all([
    getArticles(),
    getData<Category[]>("/categories"),
  ]);

  return {
    articles: articles ?? [],
    categories: categories ?? [],
    hasLoadError: articles === null || categories === null,
  };
}
