import { beforeEach, describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { ArtistCredits } from "./ArtistCredits";
import { useUIStore } from "../../stores/uiStore";

describe("ArtistCredits", () => {
  beforeEach(() => {
    useUIStore.setState({ activePage: "home", selectedId: null });
  });

  it("renders independent click targets for multi-artist collaborations and ignores separator clicks", () => {
    render(
      <ArtistCredits
        artists={[
          { id: "UC-kendrick", name: "Kendrick Lamar", role: "primary", providerId: "UC-kendrick" },
          { id: "UC-sza", name: "SZA", role: "primary", providerId: "UC-sza" },
        ]}
        fallbackName="Kendrick Lamar & SZA"
        fallbackId="UC-kendrick"
      />
    );

    const kendrickBtn = screen.getByRole("button", { name: "Kendrick Lamar" });
    const szaBtn = screen.getByRole("button", { name: "SZA" });
    const sep = screen.getByText("&");

    fireEvent.click(sep);
    expect(useUIStore.getState().activePage).toBe("home");

    fireEvent.click(kendrickBtn);
    expect(useUIStore.getState().activePage).toBe("artist");
    expect(useUIStore.getState().selectedId).toBe("UC-kendrick");

    useUIStore.setState({ activePage: "home", selectedId: null });
    fireEvent.click(szaBtn);
    expect(useUIStore.getState().activePage).toBe("artist");
    expect(useUIStore.getState().selectedId).toBe("UC-sza");
  });

  it("preserves single-entity names containing ampersands or commas", () => {
    render(
      <ArtistCredits
        fallbackName="Earth, Wind & Fire"
        fallbackId="UC-ewf"
      />
    );

    const btn = screen.getByRole("button", { name: "Earth, Wind & Fire" });
    fireEvent.click(btn);
    expect(useUIStore.getState().activePage).toBe("artist");
    expect(useUIStore.getState().selectedId).toBe("UC-ewf");
  });

  it("handles 3+ primary artists and featured artists independently", () => {
    render(
      <ArtistCredits
        artists={[
          { id: "UC-1", name: "Artist One", role: "primary", providerId: "UC-1" },
          { id: "UC-2", name: "Artist Two", role: "primary", providerId: "UC-2" },
          { id: "UC-3", name: "Artist Three", role: "primary", providerId: "UC-3" },
          { id: "UC-4", name: "Feat Four", role: "featured", providerId: "UC-4" },
          { id: "UC-5", name: "Feat Five", role: "featured", providerId: "UC-5" },
        ]}
        fallbackName="Artist One, Artist Two & Artist Three feat. Feat Four, Feat Five"
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "Artist Two" }));
    expect(useUIStore.getState().selectedId).toBe("UC-2");

    fireEvent.click(screen.getByRole("button", { name: "Feat Five" }));
    expect(useUIStore.getState().selectedId).toBe("UC-5");
  });

  it("renders non-interactive spans when interactive=false", () => {
    render(
      <ArtistCredits
        interactive={false}
        artists={[
          { id: "UC-kendrick", name: "Kendrick Lamar", role: "primary", providerId: "UC-kendrick" },
          { id: "UC-sza", name: "SZA", role: "primary", providerId: "UC-sza" },
        ]}
        fallbackName="Kendrick Lamar & SZA"
      />
    );

    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.getByText("Kendrick Lamar")).toBeInTheDocument();
    expect(screen.getByText("SZA")).toBeInTheDocument();
  });
});
