import { useEffect, useRef } from 'react';

interface VideoLayerProps {
  src: string;
  poster?: string;
  powerSaver: boolean;
}

export function VideoLayer({ src, poster, powerSaver }: VideoLayerProps) {
  const videoRef = useRef<HTMLVideoElement | null>(null);

  useEffect(() => {
    const vid = videoRef.current;
    if (!vid || powerSaver) return;

    const handleVisibility = () => {
      if (document.hidden) {
        vid.pause();
      } else {
        void vid.play().catch(() => {});
      }
    };

    if (!document.hidden) {
      void vid.play().catch(() => {});
    }
    document.addEventListener('visibilitychange', handleVisibility);
    return () => document.removeEventListener('visibilitychange', handleVisibility);
  }, [src, powerSaver]);

  if (!src) return null;

  if (powerSaver && poster) {
    return <img src={poster} alt="" className="w-full h-full object-cover" />;
  }

  return (
    <video
      ref={videoRef}
      src={src}
      poster={poster || undefined}
      muted
      loop
      playsInline
      preload="metadata"
      className="w-full h-full object-cover"
    />
  );
}

/**
 * Extracts frame-0 from a selected local video File into a WebP/JPEG Blob for instant poster display.
 */
export function extractVideoPosterBlob(file: File): Promise<Blob | null> {
  return new Promise((resolve) => {
    const objectUrl = URL.createObjectURL(file);
    const video = document.createElement('video');
    video.muted = true;
    video.playsInline = true;
    video.preload = 'metadata';
    video.src = objectUrl;

    const cleanup = () => {
      URL.revokeObjectURL(objectUrl);
    };

    const timer = window.setTimeout(() => {
      cleanup();
      resolve(null);
    }, 3500);

    video.onloadeddata = () => {
      const targetTime = Math.min(0.25, (video.duration || 1) * 0.05);
      video.currentTime = targetTime;
    };

    video.onseeked = () => {
      window.clearTimeout(timer);
      try {
        const maxW = 1280;
        const scale = video.videoWidth > maxW ? maxW / video.videoWidth : 1;
        const canvas = document.createElement('canvas');
        canvas.width = Math.max(1, Math.floor((video.videoWidth || 640) * scale));
        canvas.height = Math.max(1, Math.floor((video.videoHeight || 360) * scale));
        const ctx = canvas.getContext('2d');
        if (!ctx) {
          cleanup();
          resolve(null);
          return;
        }
        ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
        canvas.toBlob(
          (blob) => {
            cleanup();
            resolve(blob);
          },
          'image/webp',
          0.8
        );
      } catch {
        cleanup();
        resolve(null);
      }
    };

    video.onerror = () => {
      window.clearTimeout(timer);
      cleanup();
      resolve(null);
    };
  });
}
