import type {
  ApiResult,
  Article,
  ArticleCollection,
  Category,
  CategoryArticles,
  HomeContent,
  Pagination,
} from "@/types/content";

type Envelope<T> = { data?: T; meta?: Pagination | null };
type ArticleQuery = { category?: string; page?: number; pageSize?: number; q?: string };

function apiBaseUrl() {
  const baseUrl =
    process.env.INTERNAL_API_URL ??
    process.env.NEXT_PUBLIC_API_URL ??
    "http://localhost:5000/api/v1";
  return baseUrl.replace(/\/$/, "");
}

async function request<T>(path: string): Promise<ApiResult<Envelope<T>>> {
  try {
    const response = await fetch(`${apiBaseUrl()}${path}`, {
      cache: "no-store",
      signal: AbortSignal.timeout(3500),
    });
    if (response.status === 404) {
      return { data: null, unavailable: false, notFound: true };
    }
    if (!response.ok) {
      return { data: null, unavailable: true, notFound: false };
    }

    const body = (await response.json()) as Envelope<T>;
    return {
      data: body.data === undefined ? null : body,
      unavailable: false,
      notFound: false,
    };
  } catch {
    return { data: null, unavailable: true, notFound: false };
  }
}

function articleQueryString(query: ArticleQuery) {
  const params = new URLSearchParams();
  params.set("page", String(query.page ?? 1));
  params.set("page_size", String(query.pageSize ?? 12));
  params.set("sort", "newest");
  if (query.category) params.set("category", query.category);
  if (query.q) params.set("q", query.q);
  return `?${params.toString()}`;
}

export async function getPublicArticles(
  query: ArticleQuery = {},
): Promise<ApiResult<ArticleCollection>> {
  const result = await request<Article[]>(`/articles${articleQueryString(query)}`);
  if (!result.data?.data || !Array.isArray(result.data.data)) {
    return { data: null, unavailable: result.unavailable, notFound: result.notFound };
  }

  return {
    data: { articles: result.data.data, pagination: result.data.meta ?? null },
    unavailable: false,
    notFound: false,
  };
}

export async function getPublicArticle(slug: string): Promise<ApiResult<Article>> {
  const result = await request<Article>(`/articles/${encodeURIComponent(slug)}`);
  return {
    data: result.data?.data ?? null,
    unavailable: result.unavailable,
    notFound: result.notFound,
  };
}

export async function getPublicCategories(): Promise<ApiResult<Category[]>> {
  const result = await request<Category[]>("/categories");
  return {
    data: Array.isArray(result.data?.data) ? result.data.data : null,
    unavailable: result.unavailable,
    notFound: result.notFound,
  };
}

export async function getPublicCategory(
  slug: string,
  page = 1,
  q?: string,
): Promise<ApiResult<CategoryArticles>> {
  const result = await request<{ category: Category; articles: Article[] }>(
    `/categories/${encodeURIComponent(slug)}${articleQueryString({ page, q })}`,
  );
  const payload = result.data?.data;
  if (!payload?.category || !Array.isArray(payload.articles)) {
    return { data: null, unavailable: result.unavailable, notFound: result.notFound };
  }

  return {
    data: {
      category: payload.category,
      articles: payload.articles,
      pagination: result.data?.meta ?? null,
    },
    unavailable: false,
    notFound: false,
  };
}

export async function getHomeContent(): Promise<HomeContent> {
  const [articlesResult, categoriesResult] = await Promise.all([
    getPublicArticles({ pageSize: 4 }),
    getPublicCategories(),
  ]);

  return {
    articles: articlesResult.data?.articles ?? [],
    categories: categoriesResult.data ?? [],
    articlesLoadError: articlesResult.unavailable,
    categoriesLoadError: categoriesResult.unavailable,
  };
}
