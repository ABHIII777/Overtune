import { useEffect, useState } from "react";
import { AlbumArtwork } from "./AlbumArtwork";
import { TrackInformation } from "./TrackInformation";
import { ProgressBar } from "./ProgressBar";
import { PlaybackControls } from "./PlaybackControls";
import { TrackActions } from "./TrackActions";
import { overtuneClient } from "../../../services/overtuneClient";
import { usePlayback } from "../../../hooks/usePlayback";
import { Status } from "../../../../bindings/overtune/internal/playback/models";
import { getNextTransitionMode } from "../../../utils/transition";

const EMPTY_BANDS = Array.from({ length: 12 }, () => 0.08);

interface PlayerViewProps {
  ambientGlow?: string;
}

export function PlayerView({ ambientGlow }: PlayerViewProps) {
  const {
    state,
    togglePlayPause,
    previousTrack,
    nextTrack,
    seek,
    toggleShuffle,
    cycleRepeat,
    setVolume,
    toggleMute,
    setTransitionMode,
  } = usePlayback();

  const [bands, setBands] = useState<number[]>(EMPTY_BANDS);
  const track = state.currentTrack;

  useEffect(() => {
    return overtuneClient.subscribeAudioLevels((levels) => {
      if (levels.bands && levels.bands.length === 12) {
        setBands(levels.bands.map((b) => Math.max(0.08, Math.min(1, b))));
      }
    });
  }, []);

  if (!track) return null;

  const isPlaying = state.status === Status.StatusPlaying;
  const duration = state.durationMs || track.durationMs || 0;

  return (
    <div className="mx-auto flex min-h-full w-full max-w-6xl flex-col items-center justify-center gap-8 px-6 py-6 lg:flex-row lg:gap-16 lg:px-12">
      {/* Left: Commanding Artwork Centerpiece + Restrained Spectrum */}
      <div className="flex flex-col items-center">
        <AlbumArtwork
          artworkUrl={track.artworkUrl}
          title={track.title}
          albumTitle={track.albumTitle}
          isPlaying={isPlaying}
          size="lg"
          ambientGlow={ambientGlow}
        />

        <div
          aria-label="Audio spectrum"
          className="mt-5 flex h-5 items-end justify-center gap-1 opacity-75"
        >
          {bands.map((val, idx) => (
            <span
              key={idx}
              className="w-1 rounded-full bg-[#F0B994]/80 transition-all duration-75"
              style={{ height: `${Math.round(val * 20)}px` }}
            />
          ))}
        </div>
      </div>

      {/* Right: Editorial Metadata, Scrubber, Controls & Actions */}
      <div className="flex w-full max-w-[460px] flex-col items-center space-y-6 lg:items-stretch">
        <TrackInformation track={track} />

        <ProgressBar
          positionMs={state.positionMs}
          durationMs={duration}
          isPlaying={isPlaying}
          isBuffering={Boolean(state.buffering)}
          trackId={track.id}
          onSeek={(ms) => void seek(ms)}
        />

        <PlaybackControls
          isPlaying={isPlaying}
          shuffle={state.shuffle}
          repeat={state.repeat}
          volume={state.volume}
          isMuted={state.isMuted}
          onTogglePlayPause={() => void togglePlayPause()}
          onPrevious={() => void previousTrack()}
          onNext={() => void nextTrack()}
          onToggleShuffle={() => void toggleShuffle()}
          onCycleRepeat={() => void cycleRepeat()}
          onSetVolume={(v) => void setVolume(v)}
          onToggleMute={() => void toggleMute()}
        />

        <TrackActions
          track={track}
          transition={state.transition}
          flowStatus={state.flowStatus}
          onCycleTransition={() =>
            void setTransitionMode(getNextTransitionMode(state.transition))
          }
        />
      </div>
    </div>
  );
}
