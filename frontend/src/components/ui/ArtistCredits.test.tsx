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
});
