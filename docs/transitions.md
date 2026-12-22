# Flow — Intelligent Transition Engine

## Overview

Flow (`internal/transition/`) separates **audio analysis**, **transition planning**, and **dual-deck execution**.

1. **Analyzer (`analyzer.go`):** Extracts BPM (onset autocorrelation), RMS/LUFS loudness, energy, intro/outro silence boundaries, beat grid, and confidence scores from decoded PCM.
2. **Planner (`planner.go`):** Evaluates BPM compatibility (within +/- 6% tempo adjustment), Camelot wheel harmonic compatibility (`8A` <-> `9A` / `8B`), loudness normalization (`-14 LUFS`), and confidence thresholds.
   - High-confidence compatible tracks -> `flow_harmonic` or `flow_beat_matched`.
   - Large BPM mismatch -> `gapless`.
   - Missing or low-confidence analysis -> safe fallback to `crossfade`.
3. **Executor (`executor.go`):** Automates `audio.Mixer` `DeckA` and `DeckB` gains using equal-power crossfade curves (`cos`/`sin`).
