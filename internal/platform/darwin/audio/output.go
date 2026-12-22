//go:build darwin

package audio

/*
#cgo LDFLAGS: -framework AudioToolbox -framework CoreFoundation
#include <AudioToolbox/AudioToolbox.h>
#include <stdint.h>

extern void overtuneAudioQueueCallback(void *inUserData, AudioQueueRef inAQ, AudioQueueBufferRef inBuffer);

static OSStatus createOvertuneAudioQueue(
	double sampleRate,
	UInt32 channels,
	void *userData,
	AudioQueueRef *outQueue
) {
	AudioStreamBasicDescription fmt = {0};
	fmt.mSampleRate = sampleRate;
	fmt.mFormatID = kAudioFormatLinearPCM;
	fmt.mFormatFlags = kAudioFormatFlagIsFloat | kAudioFormatFlagIsPacked;
	fmt.mBytesPerPacket = channels * sizeof(Float32);
	fmt.mFramesPerPacket = 1;
	fmt.mBytesPerFrame = channels * sizeof(Float32);
	fmt.mChannelsPerFrame = channels;
	fmt.mBitsPerChannel = 32;

	return AudioQueueNewOutput(
		&fmt,
		overtuneAudioQueueCallback,
		userData,
		NULL,
		kCFRunLoopCommonModes,
		0,
		outQueue
	);
}
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"sync"
	"unsafe"

	"overtune/internal/audio"
)

const (
	numBuffers    = 3
	bufferFrames  = 2048
	channelCount  = 2
	sampleRateHz  = 48000
	bufferSamples = bufferFrames * channelCount
	bufferBytes   = bufferSamples * 4
)

// CoreAudioOutput implements audio.OutputDevice using Apple's AudioToolbox AudioQueue API.
type CoreAudioOutput struct {
	mu      sync.Mutex
	queue   C.AudioQueueRef
	buffers [numBuffers]C.AudioQueueBufferRef
	handle  cgo.Handle
	render  audio.RenderFunc
	running bool
}

// NewCoreAudioOutput creates a macOS Core Audio output device.
func NewCoreAudioOutput() *CoreAudioOutput {
	return &CoreAudioOutput{}
}

//export overtuneAudioQueueCallback
func overtuneAudioQueueCallback(
	inUserData unsafe.Pointer,
	inAQ C.AudioQueueRef,
	inBuffer C.AudioQueueBufferRef,
) {
	if inUserData == nil || inBuffer == nil {
		return
	}
	h := cgo.Handle(inUserData)
	out, ok := h.Value().(*CoreAudioOutput)
	if !ok || out == nil {
		return
	}

	samples := unsafe.Slice((*float32)(inBuffer.mAudioData), bufferSamples)
	if out.render != nil {
		out.render(samples)
	} else {
		clear(samples)
	}
	inBuffer.mAudioDataByteSize = C.UInt32(bufferBytes)
	C.AudioQueueEnqueueBuffer(inAQ, inBuffer, 0, nil)
}

func (o *CoreAudioOutput) Start(render audio.RenderFunc) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.running {
		_ = o.stopLocked()
	}

	o.render = render
	o.handle = cgo.NewHandle(o)

	var q C.AudioQueueRef
	status := C.createOvertuneAudioQueue(
		C.double(sampleRateHz),
		C.UInt32(channelCount),
		unsafe.Pointer(o.handle),
		&q,
	)
	if status != 0 {
		o.handle.Delete()
		o.handle = 0
		return fmt.Errorf("AudioQueueNewOutput failed with OSStatus %d", int(status))
	}
	o.queue = q

	for i := 0; i < numBuffers; i++ {
		var buf C.AudioQueueBufferRef
		if st := C.AudioQueueAllocateBuffer(o.queue, C.UInt32(bufferBytes), &buf); st != 0 {
			_ = o.stopLocked()
			return fmt.Errorf("AudioQueueAllocateBuffer failed with OSStatus %d", int(st))
		}
		o.buffers[i] = buf
		samples := unsafe.Slice((*float32)(buf.mAudioData), bufferSamples)
		clear(samples)
		buf.mAudioDataByteSize = C.UInt32(bufferBytes)
		C.AudioQueueEnqueueBuffer(o.queue, buf, 0, nil)
	}

	if st := C.AudioQueueStart(o.queue, nil); st != 0 {
		_ = o.stopLocked()
		return fmt.Errorf("AudioQueueStart failed with OSStatus %d", int(st))
	}
	o.running = true
	return nil
}

func (o *CoreAudioOutput) Pause() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.running || o.queue == nil {
		return nil
	}
	if st := C.AudioQueuePause(o.queue); st != 0 {
		return fmt.Errorf("AudioQueuePause failed with OSStatus %d", int(st))
	}
	return nil
}

func (o *CoreAudioOutput) Resume() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.running || o.queue == nil {
		return nil
	}
	if st := C.AudioQueueStart(o.queue, nil); st != 0 {
		return fmt.Errorf("AudioQueueStart(resume) failed with OSStatus %d", int(st))
	}
	return nil
}

func (o *CoreAudioOutput) Stop() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.stopLocked()
}

func (o *CoreAudioOutput) Close() error {
	return o.Stop()
}

func (o *CoreAudioOutput) stopLocked() error {
	o.running = false
	if o.queue != nil {
		C.AudioQueueStop(o.queue, C.Boolean(1))
		C.AudioQueueDispose(o.queue, C.Boolean(1))
		o.queue = nil
	}
	for i := range o.buffers {
		o.buffers[i] = nil
	}
	if o.handle != 0 {
		o.handle.Delete()
		o.handle = 0
	}
	return nil
}
