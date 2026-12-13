import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderWithProviders, withEventId } from "../test/utils";
import { DiscoveryFeed } from "./DiscoveryFeed";
import { EventDetail } from "./EventDetail";
import { SemanticRecommendations } from "./SemanticRecommendations";

const RoutedEventDetail = withEventId(EventDetail);

describe("Semantic recommendation explanations", () => {
  it.each([
    ["Recommended for you", "Semantic Web",
      "Recommended because you follow Semantic Web and this event teaches Linked Data."],
    ["Based on your attendance", "Same category",
      "Similar to Intro to SPARQL Workshop, which you attended. Match: Same category."],
  ])("explains recommendations in %s", async (title, reason, explanation) => {
    renderWithProviders(<DiscoveryFeed />);

    const section = await screen.findByRole("region", { name: title });

    const button = within(section).getByRole("button", {
      name: `Why this? Matches: ${reason}`,
    });

    await userEvent.click(button);

    expect(within(section).getByText(explanation)).toBeInTheDocument();
  });

  it.each([
    ["Events in the same category", "Workshop",
      "This event belongs to the same category: Workshop."],
    ["Events with shared topics", "Linked Data",
      "This event shares the topic Linked Data."],
  ])("explains related events in %s", async (title, reason, explanation) => {
    renderWithProviders(<RoutedEventDetail />, {
      initialEntries: ["/events/evt-sparql"],
      path: "/events/:eventId",
    });

    const section = await screen.findByRole("region", { name: title });

    const button = within(section).getByRole("button", {
      name: `Why this? Matches: ${reason}`,
    });

    await userEvent.click(button);

    expect(within(section).getByText(explanation)).toBeInTheDocument();
  });

  it.each([undefined, []])(
    "hides the section when recommendations are unavailable or empty",
    (recommendations) => {
      renderWithProviders(
        <SemanticRecommendations
          id="test-heading"
          title="Semantic suggestions"
          badge="Matched"
          recommendations={recommendations}
        />
      );

      expect(screen.queryByRole("region", {
        name: "Semantic suggestions",
      })).not.toBeInTheDocument();
    }
  );
});
