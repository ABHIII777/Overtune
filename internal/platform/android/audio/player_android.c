#ifdef __ANDROID__
#include <jni.h>
#include <stdlib.h>
#include <string.h>

extern void goAndroidAudioOnCompletion(void);
extern void goAndroidAudioOnError(char *msg);

static JavaVM *g_vm = NULL;
static jclass g_player_cls = NULL;

static jmethodID g_mid_play = NULL;
static jmethodID g_mid_pause = NULL;
static jmethodID g_mid_resume = NULL;
static jmethodID g_mid_stop = NULL;
static jmethodID g_mid_seek = NULL;
static jmethodID g_mid_set_vol = NULL;
static jmethodID g_mid_set_muted = NULL;
static jmethodID g_mid_get_pos = NULL;
static jmethodID g_mid_is_buf = NULL;

static JNIEnv *attach_env(int *did_attach) {
    *did_attach = 0;
    if (g_vm == NULL) return NULL;
    JNIEnv *env = NULL;
    jint rc = (*g_vm)->GetEnv(g_vm, (void **)&env, JNI_VERSION_1_6);
    if (rc == JNI_EDETACHED) {
        if ((*g_vm)->AttachCurrentThread(g_vm, &env, NULL) != JNI_OK) {
            return NULL;
        }
        *did_attach = 1;
    } else if (rc != JNI_OK) {
        return NULL;
    }
    return env;
}

static void detach_env(int did_attach) {
    if (did_attach && g_vm != NULL) {
        (*g_vm)->DetachCurrentThread(g_vm);
    }
}

JNIEXPORT void JNICALL
Java_com_wails_app_OvertuneAudioPlayer_nativeInit(JNIEnv *env, jclass cls) {
    (*env)->GetJavaVM(env, &g_vm);
    if (g_player_cls != NULL) {
        (*env)->DeleteGlobalRef(env, g_player_cls);
    }
    g_player_cls = (jclass)(*env)->NewGlobalRef(env, cls);
    g_mid_play = (*env)->GetStaticMethodID(env, g_player_cls, "playUrl", "(Ljava/lang/String;Ljava/lang/String;JZ)V");
    g_mid_pause = (*env)->GetStaticMethodID(env, g_player_cls, "pause", "()V");
    g_mid_resume = (*env)->GetStaticMethodID(env, g_player_cls, "resume", "()V");
    g_mid_stop = (*env)->GetStaticMethodID(env, g_player_cls, "stop", "()V");
    g_mid_seek = (*env)->GetStaticMethodID(env, g_player_cls, "seekToMs", "(J)V");
    g_mid_set_vol = (*env)->GetStaticMethodID(env, g_player_cls, "setVolume", "(F)V");
    g_mid_set_muted = (*env)->GetStaticMethodID(env, g_player_cls, "setMuted", "(Z)V");
    g_mid_get_pos = (*env)->GetStaticMethodID(env, g_player_cls, "getPositionMs", "()J");
    g_mid_is_buf = (*env)->GetStaticMethodID(env, g_player_cls, "isBuffering", "()Z");
}

JNIEXPORT void JNICALL
Java_com_wails_app_OvertuneAudioPlayer_nativeOnCompletion(JNIEnv *env, jclass cls) {
    (void)env;
    (void)cls;
    goAndroidAudioOnCompletion();
}

JNIEXPORT void JNICALL
Java_com_wails_app_OvertuneAudioPlayer_nativeOnError(JNIEnv *env, jclass cls, jstring msg) {
    (void)cls;
    if (msg == NULL) {
        goAndroidAudioOnError(strdup("unknown playback error"));
        return;
    }
    const char *utf = (*env)->GetStringUTFChars(env, msg, NULL);
    char *copy = utf ? strdup(utf) : strdup("unknown playback error");
    if (utf) {
        (*env)->ReleaseStringUTFChars(env, msg, utf);
    }
    goAndroidAudioOnError(copy);
}

int android_audio_play_url(const char *url, const char *headers_json, long long start_at_ms, int start_paused) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (!env || !g_player_cls || !g_mid_play) {
        detach_env(attached);
        return -1;
    }
    jstring jurl = (*env)->NewStringUTF(env, url ? url : "");
    jstring jhdr = (*env)->NewStringUTF(env, headers_json ? headers_json : "");
    (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_play, jurl, jhdr, (jlong)start_at_ms, (jboolean)(start_paused ? JNI_TRUE : JNI_FALSE));
    (*env)->DeleteLocalRef(env, jurl);
    (*env)->DeleteLocalRef(env, jhdr);
    detach_env(attached);
    return 0;
}

void android_audio_pause(void) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_pause) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_pause);
    }
    detach_env(attached);
}

void android_audio_resume(void) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_resume) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_resume);
    }
    detach_env(attached);
}

void android_audio_stop(void) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_stop) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_stop);
    }
    detach_env(attached);
}

void android_audio_seek_ms(long long ms) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_seek) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_seek, (jlong)ms);
    }
    detach_env(attached);
}

void android_audio_set_volume(float vol) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_set_vol) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_set_vol, (jfloat)vol);
    }
    detach_env(attached);
}

void android_audio_set_muted(int muted) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_set_muted) {
        (*env)->CallStaticVoidMethod(env, g_player_cls, g_mid_set_muted, (jboolean)(muted ? JNI_TRUE : JNI_FALSE));
    }
    detach_env(attached);
}

long long android_audio_get_position_ms(void) {
    long long pos = 0;
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_get_pos) {
        pos = (long long)(*env)->CallStaticLongMethod(env, g_player_cls, g_mid_get_pos);
    }
    detach_env(attached);
    return pos;
}

int android_audio_is_buffering(void) {
    int buf = 0;
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env && g_player_cls && g_mid_is_buf) {
        buf = (*env)->CallStaticBooleanMethod(env, g_player_cls, g_mid_is_buf) ? 1 : 0;
    }
    detach_env(attached);
    return buf;
}
#endif
