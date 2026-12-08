import { useEffect, useState } from 'react';

interface ImageSlideshowLayerProps {
  urls: string[];
  intervalMinutes: number;
}

export function ImageSlideshowLayer({ urls, intervalMinutes }: ImageSlideshowLayerProps) {
  const [index, setIndex] = useState(0);

  useEffect(() => {
    setIndex(0);
    if (urls.length <= 1) return;

    const ms = Math.max(1, intervalMinutes || 5) * 60 * 1000;
    const timer = window.setInterval(() => {
      if (!document.hidden) {
        setIndex((i) => (i + 1) % urls.length);
      }
    }, ms);
    return () => window.clearInterval(timer);
  }, [urls, intervalMinutes]);

  if (urls.length === 0) return null;

  return (
    <div className="absolute inset-0">
      {urls.map((url, idx) => (
        <img
          key={`${url}-${idx}`}
          src={url}
          alt=""
          className={`absolute inset-0 w-full h-full object-cover transition-opacity duration-1000 ${
            idx === index % urls.length ? 'opacity-100' : 'opacity-0'
          }`}
        />
      ))}
    </div>
  );
}
