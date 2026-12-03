import { ArticleSection } from "@/components/home/article-section";
import { CategorySection } from "@/components/home/category-section";
import { HomeHero } from "@/components/home/home-hero";
import { MissionSection } from "@/components/home/mission-section";
import { getHomeContent } from "@/lib/api/public-content";
import { createPageMetadata } from "@/lib/seo/page-metadata";

export const metadata = createPageMetadata({
  title: "Belajar Pertanian Modern",
  description:
    "Temukan panduan praktis hidroponik dan pertanian modern yang mudah dipahami di Hidropedia.",
  canonical: "/",
});

export default async function Home() {
  const content = await getHomeContent();

  return (
    <>
      <HomeHero />
      <CategorySection
        categories={content.categories}
        hasLoadError={content.categoriesLoadError}
      />
      <ArticleSection
        articles={content.articles}
        hasLoadError={content.articlesLoadError}
      />
      <MissionSection />
    </>
  );
}
