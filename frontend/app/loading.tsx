function SkeletonBlock({ className }: { className: string }) {
  return (
    <div
      aria-hidden="true"
      className={`rounded-input bg-surface-muted motion-safe:animate-pulse dark:bg-dark-surface-muted ${className}`}
    />
  );
}

export default function Loading() {
  return (
    <section
      aria-busy="true"
      className="mx-auto w-[calc(100%-2rem)] max-w-content py-10 md:w-[calc(100%-4rem)] md:py-16 xl:w-[calc(100%-5rem)]"
    >
      <p className="sr-only" role="status">Konten sedang dimuat.</p>
      <SkeletonBlock className="h-3 w-28" />
      <SkeletonBlock className="mt-4 h-10 w-3/4 max-w-xl" />
      <SkeletonBlock className="mt-3 h-5 w-full max-w-[640px]" />
      <SkeletonBlock className="mt-8 h-11 w-full max-w-[560px]" />
      <div className="mt-8 grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 xl:gap-6">
        {Array.from({ length: 6 }, (_, index) => (
          <div
            className="overflow-hidden rounded-card border border-border dark:border-dark-border"
            key={index}
          >
            <SkeletonBlock className="aspect-[1.7/1] rounded-none" />
            <div className="grid gap-3 p-4">
              <SkeletonBlock className="h-3 w-24" />
              <SkeletonBlock className="h-6 w-full" />
              <SkeletonBlock className="h-4 w-4/5" />
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
