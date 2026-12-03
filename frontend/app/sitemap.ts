import type { MetadataRoute } from "next";
import {
  getPublicArticles,
  getPublicCategories,
} from "@/lib/api/public-content";
import { getSiteUrl } from "@/lib/seo/site-url";

const pageSize = 50;
const maxArticlePages = 1_000;
const articleBatchSize = 10;

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const siteUrl = getSiteUrl();
  const [categoriesResult, firstPageResult] = await Promise.all([
    getPublicCategories(),
    getPublicArticles({ pageSize }),
  ]);

  if (!categoriesResult.data) {
    throw new Error("Unable to load public categories for the sitemap.");
  }
  if (!firstPageResult.data) {
    throw new Error("Unable to load public articles for the sitemap.");
  }

  const articles = [...firstPageResult.data.articles];
  const totalPages = Math.min(
    firstPageResult.data.pagination?.total_pages ?? 1,
    maxArticlePages,
  );
  if ((firstPageResult.data.pagination?.total_pages ?? 1) > maxArticlePages) {
    throw new Error("The public article count exceeds the sitemap page limit.");
  }

  for (let firstPage = 2; firstPage <= totalPages; firstPage += articleBatchSize) {
    const pages = Array.from(
      { length: Math.min(articleBatchSize, totalPages - firstPage + 1) },
      (_, index) => firstPage + index,
    );
    const results = await Promise.all(
      pages.map((page) => getPublicArticles({ page, pageSize })),
    );

    if (results.some((result) => !result.data)) {
      throw new Error("Unable to load all public articles for the sitemap.");
    }

    articles.push(...results.flatMap((result) => result.data?.articles ?? []));
  }

  const entries = new Map<string, MetadataRoute.Sitemap[number]>();
  const addEntry = (path: string, lastModified?: string) => {
    const url = new URL(path, siteUrl).toString();
    entries.set(url, { url, ...(lastModified ? { lastModified } : {}) });
  };

  [
    "/",
    "/articles",
    "/categories",
    "/about",
    "/contact",
  ].forEach((path) => addEntry(path));
  categoriesResult.data.forEach((category) => {
    addEntry(`/categories/${encodeURIComponent(category.slug)}`);
  });
  articles.forEach((article) => {
    addEntry(
      `/articles/${encodeURIComponent(article.slug)}`,
      article.updated_at ?? article.published_at ?? undefined,
    );
  });

  return [...entries.values()];
}
