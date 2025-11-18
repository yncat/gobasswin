package gobass

import (
	"sync"
	"syscall"
)

// Callback function types
type (
	// STREAMPROC is called to generate sample data for a user stream
	// Parameters: handle, buffer, length, user
	// Return: length of data written to buffer
	STREAMPROC func(handle HSTREAM, buffer uintptr, length uint32, user uintptr) uint32

	// DOWNLOADPROC is called during downloading of an internet stream
	// Parameters: buffer, length, user
	DOWNLOADPROC func(buffer uintptr, length uint32, user uintptr)

	// SYNCPROC is called when a sync event occurs
	// Parameters: handle, channel, data, user
	SYNCPROC func(handle HSYNC, channel uint32, data uint32, user uintptr)

	// DSPPROC is called to process sample data
	// Parameters: handle, channel, buffer, length, user
	DSPPROC func(handle HDSP, channel uint32, buffer uintptr, length uint32, user uintptr)

	// RECORDPROC is called with new recorded sample data
	// Parameters: handle, buffer, length, user
	// Return: TRUE = continue recording, FALSE = stop
	RECORDPROC func(handle HRECORD, buffer uintptr, length uint32, user uintptr) int32

	// FILECLOSEPROC is called to close a user file stream
	// Parameters: user
	FILECLOSEPROC func(user uintptr)

	// FILELENPROC is called to get the length of a user file stream
	// Parameters: user
	// Return: file length
	FILELENPROC func(user uintptr) uint64

	// FILEREADPROC is called to read from a user file stream
	// Parameters: buffer, length, user
	// Return: number of bytes read
	FILEREADPROC func(buffer uintptr, length uint32, user uintptr) uint32

	// FILESEEKPROC is called to seek in a user file stream
	// Parameters: offset, user
	// Return: TRUE = success, FALSE = failure
	FILESEEKPROC func(offset uint64, user uintptr) int32
)

var (
	// Callback storage to prevent GC
	callbacksMu     sync.RWMutex
	streamCallbacks  = make(map[uintptr]STREAMPROC)
	syncCallbacks    = make(map[uintptr]SYNCPROC)
	dspCallbacks     = make(map[uintptr]DSPPROC)
	recordCallbacks  = make(map[uintptr]RECORDPROC)
	downloadCallbacks = make(map[uintptr]DOWNLOADPROC)
	fileCloseCallbacks = make(map[uintptr]FILECLOSEPROC)
	fileLenCallbacks = make(map[uintptr]FILELENPROC)
	fileReadCallbacks = make(map[uintptr]FILEREADPROC)
	fileSeekCallbacks = make(map[uintptr]FILESEEKPROC)

	callbackIDCounter uintptr
)

// registerStreamCallback registers a stream callback and returns a callback pointer
func registerStreamCallback(fn STREAMPROC) uintptr {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	callbackIDCounter++
	id := callbackIDCounter
	streamCallbacks[id] = fn

	// Create syscall callback
	cb := syscall.NewCallback(func(handle HSTREAM, buffer uintptr, length uint32, user uintptr) uint32 {
		callbacksMu.RLock()
		fn, ok := streamCallbacks[user]
		callbacksMu.RUnlock()
		if !ok {
			return 0
		}
		return fn(handle, buffer, length, user)
	})

	return cb
}

// registerSyncCallback registers a sync callback and returns a callback pointer
func registerSyncCallback(fn SYNCPROC) uintptr {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	callbackIDCounter++
	id := callbackIDCounter
	syncCallbacks[id] = fn

	// Create syscall callback
	cb := syscall.NewCallback(func(handle HSYNC, channel uint32, data uint32, user uintptr) uintptr {
		callbacksMu.RLock()
		fn, ok := syncCallbacks[user]
		callbacksMu.RUnlock()
		if ok {
			fn(handle, channel, data, user)
		}
		return 0
	})

	return cb
}

// registerDSPCallback registers a DSP callback and returns a callback pointer
func registerDSPCallback(fn DSPPROC) uintptr {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	callbackIDCounter++
	id := callbackIDCounter
	dspCallbacks[id] = fn

	// Create syscall callback
	cb := syscall.NewCallback(func(handle HDSP, channel uint32, buffer uintptr, length uint32, user uintptr) uintptr {
		callbacksMu.RLock()
		fn, ok := dspCallbacks[user]
		callbacksMu.RUnlock()
		if ok {
			fn(handle, channel, buffer, length, user)
		}
		return 0
	})

	return cb
}

// registerRecordCallback registers a record callback and returns a callback pointer
func registerRecordCallback(fn RECORDPROC) uintptr {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	callbackIDCounter++
	id := callbackIDCounter
	recordCallbacks[id] = fn

	// Create syscall callback
	cb := syscall.NewCallback(func(handle HRECORD, buffer uintptr, length uint32, user uintptr) int32 {
		callbacksMu.RLock()
		fn, ok := recordCallbacks[user]
		callbacksMu.RUnlock()
		if !ok {
			return 0
		}
		return fn(handle, buffer, length, user)
	})

	return cb
}

// registerDownloadCallback registers a download callback and returns a callback pointer
func registerDownloadCallback(fn DOWNLOADPROC) uintptr {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	callbackIDCounter++
	id := callbackIDCounter
	downloadCallbacks[id] = fn

	// Create syscall callback
	cb := syscall.NewCallback(func(buffer uintptr, length uint32, user uintptr) uintptr {
		callbacksMu.RLock()
		fn, ok := downloadCallbacks[user]
		callbacksMu.RUnlock()
		if ok {
			fn(buffer, length, user)
		}
		return 0
	})

	return cb
}

// unregisterStreamCallback removes a stream callback
func unregisterStreamCallback(id uintptr) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	delete(streamCallbacks, id)
}

// unregisterSyncCallback removes a sync callback
func unregisterSyncCallback(id uintptr) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	delete(syncCallbacks, id)
}

// unregisterDSPCallback removes a DSP callback
func unregisterDSPCallback(id uintptr) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	delete(dspCallbacks, id)
}

// unregisterRecordCallback removes a record callback
func unregisterRecordCallback(id uintptr) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	delete(recordCallbacks, id)
}

// unregisterDownloadCallback removes a download callback
func unregisterDownloadCallback(id uintptr) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	delete(downloadCallbacks, id)
}
