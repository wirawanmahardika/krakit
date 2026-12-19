import { BookMarked, Play } from "lucide-react";
import Link from "next/link";

type TutorialCardProps = {
  id: number;
  idStep: number;
  name: string;
  thumbnail: string;
  description: string;
  resourcesCount?: number;
};

export default function TutorialCard({
  id,
  idStep,
  name,
  thumbnail,
  description,
  resourcesCount,
}: TutorialCardProps) {
  return (
    <article className="card bg-base-200 border border-base-300 hover:border-primary/50 transition-all overflow-hidden group">
      <figure className="relative aspect-video bg-base-300 overflow-hidden">
        {thumbnail ? (
          <img
            src={thumbnail}
            alt={name}
            loading="lazy"
            decoding="async"
            className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center text-base-content/30">
            <Play className="size-10" />
          </div>
        )}
        <div className="absolute inset-0 bg-linear-to-t from-black/70 via-black/15 to-transparent opacity-80 group-hover:opacity-95 transition-opacity" />
        <Link
          href={`/watch/${idStep}/tutorial/${id}`}
          aria-label={`Tonton ${name}`}
          className="absolute inset-0 flex items-center justify-center"
        >
          <span className="size-12 rounded-full bg-primary text-primary-content flex items-center justify-center shadow-lg transition-transform duration-200 group-hover:scale-110">
            <Play className="size-5 fill-current ml-0.5" />
          </span>
        </Link>
        {typeof resourcesCount === "number" && resourcesCount > 0 && (
          <span className="badge badge-sm bg-base-100/85 backdrop-blur-xs border-none gap-1 absolute bottom-2.5 left-2.5 text-xs">
            <BookMarked className="size-3 text-accent" />
            {resourcesCount} referensi
          </span>
        )}
      </figure>

      <div className="card-body p-4 gap-2">
        <h3 className="card-title text-base capitalize line-clamp-1">{name}</h3>
        <p className="text-xs sm:text-sm text-base-content/70 line-clamp-2 leading-relaxed">
          {description || "Video penjelasan khusus untuk milestone ini."}
        </p>
        <div className="card-actions justify-end pt-2 mt-auto">
          <Link
            href={`/watch/${idStep}/tutorial/${id}`}
            className="btn btn-primary btn-sm gap-1.5"
          >
            <Play className="size-3.5 fill-current" />
            Tonton Materi
          </Link>
        </div>
      </div>
    </article>
  );
}
