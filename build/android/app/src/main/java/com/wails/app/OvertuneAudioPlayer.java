package com.wails.app;

import android.content.Context;
import android.media.AudioAttributes;
import android.media.MediaPlayer;
import android.net.Uri;
import android.os.Build;
import android.util.Log;

import org.json.JSONObject;

import java.util.HashMap;
import java.util.Iterator;
import java.util.Map;

/**
 * Native Android MediaPlayer bridge for Overtune's Go audio engine.
 * Driven via JNI from internal/platform/android/audio.
 */
public final class OvertuneAudioPlayer {
    private static final String TAG = "OvertuneAudioPlayer";

    private static Context appContext;
    private static MediaPlayer player;
    private static boolean prepared = false;
    private static boolean buffering = false;
    private static boolean muted = false;
    private static float volume = 1.0f;
    private static long pendingSeekMs = 0;
    private static boolean pendingPaused = false;
    private static long playGeneration = 0;

    private OvertuneAudioPlayer() {}

    public static synchronized void init(Context ctx) {
        if (ctx != null) {
            appContext = ctx.getApplicationContext();
        }
        try {
            nativeInit();
        } catch (UnsatisfiedLinkError e) {
            Log.e(TAG, "nativeInit failed", e);
        }
    }

    public static synchronized void playUrl(String url, String headersJson, long startAtMs, boolean startPaused) {
        releasePlayerLocked();
        if (appContext == null || url == null || url.isEmpty()) {
            notifyError("missing context or stream URL");
            return;
        }

        final long gen = ++playGeneration;
        pendingSeekMs = Math.max(0, startAtMs);
        pendingPaused = startPaused;
        prepared = false;
        buffering = true;

        try {
            MediaPlayer mp = new MediaPlayer();
            mp.setAudioAttributes(new AudioAttributes.Builder()
                    .setUsage(AudioAttributes.USAGE_MEDIA)
                    .setContentType(AudioAttributes.CONTENT_TYPE_MUSIC)
                    .build());

            Map<String, String> headers = parseHeaders(headersJson);
            if (!headers.isEmpty()) {
                mp.setDataSource(appContext, Uri.parse(url), headers);
            } else {
                mp.setDataSource(appContext, Uri.parse(url));
            }

            mp.setOnPreparedListener(m -> {
                synchronized (OvertuneAudioPlayer.class) {
                    if (gen != playGeneration || player != m) {
                        return;
                    }
                    prepared = true;
                    buffering = false;
                    applyVolumeLocked(m);
                    if (pendingSeekMs > 0) {
                        seekInternal(m, pendingSeekMs);
                    }
                    if (!pendingPaused) {
                        m.start();
                    }
                }
            });

            mp.setOnCompletionListener(m -> {
                boolean shouldNotify = false;
                synchronized (OvertuneAudioPlayer.class) {
                    if (gen == playGeneration && player == m) {
                        prepared = false;
                        buffering = false;
                        shouldNotify = true;
                    }
                }
                if (shouldNotify) {
                    notifyCompletion();
                }
            });

            mp.setOnErrorListener((m, what, extra) -> {
                boolean shouldNotify = false;
                synchronized (OvertuneAudioPlayer.class) {
                    if (gen == playGeneration && player == m) {
                        prepared = false;
                        buffering = false;
                        shouldNotify = true;
                    }
                }
                if (shouldNotify) {
                    notifyError("MediaPlayer error what=" + what + " extra=" + extra);
                }
                return true;
            });

            mp.setOnInfoListener((m, what, extra) -> {
                synchronized (OvertuneAudioPlayer.class) {
                    if (gen != playGeneration || player != m) {
                        return false;
                    }
                    if (what == MediaPlayer.MEDIA_INFO_BUFFERING_START) {
                        buffering = true;
                    } else if (what == MediaPlayer.MEDIA_INFO_BUFFERING_END) {
                        buffering = false;
                    }
                }
                return false;
            });

            player = mp;
            mp.prepareAsync();
        } catch (Throwable t) {
            Log.e(TAG, "playUrl failed", t);
            releasePlayerLocked();
            notifyError(t.getMessage() != null ? t.getMessage() : "MediaPlayer prepare failed");
        }
    }

    public static synchronized void pause() {
        pendingPaused = true;
        if (player != null && prepared && player.isPlaying()) {
            try {
                player.pause();
            } catch (IllegalStateException e) {
                Log.w(TAG, "pause ignored", e);
            }
        }
    }

    public static synchronized void resume() {
        pendingPaused = false;
        if (player != null && prepared && !player.isPlaying()) {
            try {
                player.start();
            } catch (IllegalStateException e) {
                Log.w(TAG, "resume ignored", e);
            }
        }
    }

    public static synchronized void stop() {
        playGeneration++;
        releasePlayerLocked();
    }

    public static synchronized void seekToMs(long ms) {
        pendingSeekMs = Math.max(0, ms);
        if (player != null && prepared) {
            seekInternal(player, pendingSeekMs);
        }
    }

    public static synchronized void setVolume(float vol) {
        volume = Math.max(0.0f, Math.min(1.0f, vol));
        if (player != null) {
            applyVolumeLocked(player);
        }
    }

    public static synchronized void setMuted(boolean isMuted) {
        muted = isMuted;
        if (player != null) {
            applyVolumeLocked(player);
        }
    }

    public static synchronized long getPositionMs() {
        if (player != null && prepared) {
            try {
                return Math.max(0, player.getCurrentPosition());
            } catch (IllegalStateException e) {
                return pendingSeekMs;
            }
        }
        return pendingSeekMs;
    }

    public static synchronized boolean isBuffering() {
        return buffering;
    }

    private static void releasePlayerLocked() {
        prepared = false;
        buffering = false;
        if (player != null) {
            try {
                player.reset();
            } catch (Throwable ignored) {}
            try {
                player.release();
            } catch (Throwable ignored) {}
            player = null;
        }
    }

    private static void applyVolumeLocked(MediaPlayer m) {
        float effective = muted ? 0.0f : volume;
        try {
            m.setVolume(effective, effective);
        } catch (IllegalStateException ignored) {}
    }

    private static void seekInternal(MediaPlayer m, long ms) {
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                m.seekTo(ms, MediaPlayer.SEEK_CLOSEST);
            } else {
                m.seekTo((int) Math.min(ms, Integer.MAX_VALUE));
            }
        } catch (IllegalStateException ignored) {}
    }

    private static Map<String, String> parseHeaders(String headersJson) {
        Map<String, String> out = new HashMap<>();
        if (headersJson == null || headersJson.isEmpty()) {
            return out;
        }
        try {
            JSONObject obj = new JSONObject(headersJson);
            Iterator<String> keys = obj.keys();
            while (keys.hasNext()) {
                String k = keys.next();
                String v = obj.optString(k, "");
                if (!k.isEmpty() && !v.isEmpty()) {
                    out.put(k, v);
                }
            }
        } catch (Throwable t) {
            Log.w(TAG, "Failed to parse headers JSON", t);
        }
        return out;
    }

    private static void notifyCompletion() {
        try {
            nativeOnCompletion();
        } catch (UnsatisfiedLinkError e) {
            Log.e(TAG, "nativeOnCompletion failed", e);
        }
    }

    private static void notifyError(String message) {
        try {
            nativeOnError(message != null ? message : "unknown playback error");
        } catch (UnsatisfiedLinkError e) {
            Log.e(TAG, "nativeOnError failed", e);
        }
    }

    private static native void nativeInit();
    private static native void nativeOnCompletion();
    private static native void nativeOnError(String message);
}
