import { useHost } from "@campus-pulse/contracts";
import { apiAssetUrl, type Recommendation } from "@campus-pulse/api";
import { Badge, RecommendationCard } from "@campus-pulse/ui";

interface Props {
  id: string;
  title: string;
  badge: string;
  recommendations?: Recommendation[];
  limit?: number;
}

export function SemanticRecommendations({
  id,
  title,
  badge,
  recommendations,
  limit = 5,
}: Props) {
  const { navigate } = useHost();

  if (!recommendations?.length) return null;

  return (
    <section aria-labelledby={id}>
      <div style={{
        display: "flex",
        alignItems: "center",
        gap: "var(--cp-space-2)",
        marginBottom: "var(--cp-space-4)",
      }}>
        <h2 id={id} className="cp-page__h2">{title}</h2>
        <Badge type="accent">{badge}</Badge>
      </div>

      <div className="s1-rec-row">
        {recommendations.slice(0, limit).map((rec) => (
          <RecommendationCard
            key={rec.event.id}
            title={rec.event.title}
            category={rec.event.category}
            dateLabel={rec.event.date.slice(5).split("-").reverse().join("/")}
            venueTimeLabel={`${rec.event.venue} · ${rec.event.startTime}–${rec.event.endTime}`}
            capacity={rec.event.capacity}
            coverSrc={apiAssetUrl(rec.event.coverUrl) ?? undefined}
            full={rec.event.full}
            matchReason={rec.matchReason}
            whyExplanation={rec.explanation}
            onOpen={() => navigate({
              page: "event",
              eventId: rec.event.id,
            })}
          />
        ))}
      </div>
    </section>
  );
}