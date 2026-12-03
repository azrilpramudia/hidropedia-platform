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
};

export type HomeContent = {
  articles: Article[];
  categories: Category[];
  hasLoadError: boolean;
};
