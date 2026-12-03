export type Category = {
  id?: string;
  name: string;
  slug: string;
  description: string | null;
};

export type Article = {
  id: string;
  title: string;
  slug: string;
  excerpt: string | null;
  category: Category | null;
  tags: { id?: string; name: string; slug: string }[];
  cover_image: { url: string; alt_text: string | null } | null;
  published_at: string | null;
  content?: string;
  author?: { id: string; name: string } | null;
  seo_title?: string | null;
  seo_description?: string | null;
  created_at?: string;
  updated_at?: string;
};

export type Pagination = {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
};

export type ArticleCollection = {
  articles: Article[];
  pagination: Pagination | null;
};

export type CategoryArticles = {
  category: Category;
  articles: Article[];
  pagination: Pagination | null;
};

export type ApiResult<T> = {
  data: T | null;
  unavailable: boolean;
  notFound: boolean;
};

export type HomeContent = {
  articles: Article[];
  categories: Category[];
  articlesLoadError: boolean;
  categoriesLoadError: boolean;
};
