package gobass

import (
	"syscall"
	"unsafe"
)

// ============================================================================
// Core functions
// ============================================================================

// BASS_GetVersion returns the version of BASS that is loaded
func BASS_GetVersion() uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_GetVersion.Call()
	return uint32(r1)
}

// BASS_ErrorGetCode returns the error code for the most recent BASS function call
func BASS_ErrorGetCode() int32 {
	if err := checkDLLLoaded(); err != nil {
		return BASS_ERROR_UNKNOWN
	}
	r1, _, _ := pBASS_ErrorGetCode.Call()
	return int32(r1)
}

// BASS_SetConfig sets the value of a config option
func BASS_SetConfig(option, value uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SetConfig.Call(uintptr(option), uintptr(value))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_GetConfig retrieves the value of a config option
func BASS_GetConfig(option uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_GetConfig.Call(uintptr(option))
	return uint32(r1)
}

// BASS_SetConfigPtr sets the value of a pointer config option
func BASS_SetConfigPtr(option uint32, value uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SetConfigPtr.Call(uintptr(option), value)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_GetConfigPtr retrieves the value of a pointer config option
func BASS_GetConfigPtr(option uint32) uintptr {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_GetConfigPtr.Call(uintptr(option))
	return r1
}

// BASS_GetDeviceInfo retrieves information on an output device
func BASS_GetDeviceInfo(device uint32, info *BASS_DEVICEINFO) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_GetDeviceInfo.Call(uintptr(device), uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Init initializes an output device
func BASS_Init(device int32, freq, flags uint32, win uintptr, clsid uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Init.Call(uintptr(device), uintptr(freq), uintptr(flags), win, clsid)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Free frees all resources used by the output device
func BASS_Free() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Free.Call()
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SetDevice sets the device to use for subsequent calls
func BASS_SetDevice(device uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SetDevice.Call(uintptr(device))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_GetDevice gets the device being used
func BASS_GetDevice() uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_GetDevice.Call()
	return uint32(r1)
}

// BASS_GetInfo retrieves information on the device being used
func BASS_GetInfo(info *BASS_INFO) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_GetInfo.Call(uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Start starts the output
func BASS_Start() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Start.Call()
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Stop stops the output
func BASS_Stop() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Stop.Call()
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Pause pauses the output
func BASS_Pause() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Pause.Call()
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Update updates the output buffer
func BASS_Update(length uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Update.Call(uintptr(length))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SetVolume sets the output master volume
func BASS_SetVolume(volume float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SetVolume.Call(uintptr(*(*uint32)(unsafe.Pointer(&volume))))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_GetVolume retrieves the output master volume
func BASS_GetVolume() float32 {
	if err := checkDLLLoaded(); err != nil {
		return -1
	}
	r1, _, _ := pBASS_GetVolume.Call()
	return *(*float32)(unsafe.Pointer(&r1))
}

// ============================================================================
// Plugin functions
// ============================================================================

// BASS_PluginLoad loads a plugin
func BASS_PluginLoad(file *byte, flags uint32) (HPLUGIN, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_PluginLoad.Call(uintptr(unsafe.Pointer(file)), uintptr(flags))
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HPLUGIN(r1), nil
}

// BASS_PluginFree unloads a plugin
func BASS_PluginFree(handle HPLUGIN) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_PluginFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_PluginEnable enables or disables a plugin
func BASS_PluginEnable(handle HPLUGIN, enable int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_PluginEnable.Call(uintptr(handle), uintptr(enable))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_PluginGetInfo retrieves information on a plugin
func BASS_PluginGetInfo(handle HPLUGIN) (*BASS_PLUGININFO, error) {
	if err := checkDLLLoaded(); err != nil {
		return nil, err
	}
	r1, _, _ := pBASS_PluginGetInfo.Call(uintptr(handle))
	if r1 == 0 {
		return nil, getBASSError()
	}
	return (*BASS_PLUGININFO)(unsafe.Pointer(r1)), nil
}

// ============================================================================
// 3D functions
// ============================================================================

// BASS_Set3DFactors sets the 3D environmental factors
func BASS_Set3DFactors(distf, rollf, doppf float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Set3DFactors.Call(
		uintptr(*(*uint32)(unsafe.Pointer(&distf))),
		uintptr(*(*uint32)(unsafe.Pointer(&rollf))),
		uintptr(*(*uint32)(unsafe.Pointer(&doppf))),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Get3DFactors retrieves the 3D environmental factors
func BASS_Get3DFactors(distf, rollf, doppf *float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Get3DFactors.Call(
		uintptr(unsafe.Pointer(distf)),
		uintptr(unsafe.Pointer(rollf)),
		uintptr(unsafe.Pointer(doppf)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Set3DPosition sets the position and orientation of the listener
func BASS_Set3DPosition(pos, vel, front, top *BASS_3DVECTOR) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Set3DPosition.Call(
		uintptr(unsafe.Pointer(pos)),
		uintptr(unsafe.Pointer(vel)),
		uintptr(unsafe.Pointer(front)),
		uintptr(unsafe.Pointer(top)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Get3DPosition retrieves the position and orientation of the listener
func BASS_Get3DPosition(pos, vel, front, top *BASS_3DVECTOR) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_Get3DPosition.Call(
		uintptr(unsafe.Pointer(pos)),
		uintptr(unsafe.Pointer(vel)),
		uintptr(unsafe.Pointer(front)),
		uintptr(unsafe.Pointer(top)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_Apply3D applies changes made to 3D system
func BASS_Apply3D() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	pBASS_Apply3D.Call()
	return nil
}

// ============================================================================
// Sample functions
// ============================================================================

// BASS_SampleLoad loads a sample from a file
func BASS_SampleLoad(mem int32, file uintptr, offset, length uint64, max, flags uint32) (HSAMPLE, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_SampleLoad.Call(
		uintptr(mem),
		file,
		uintptr(offset),
		uintptr(offset>>32),
		uintptr(length),
		uintptr(length>>32),
		uintptr(max),
		uintptr(flags),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSAMPLE(r1), nil
}

// BASS_SampleCreate creates a sample
func BASS_SampleCreate(length, freq, chans, max, flags uint32) (HSAMPLE, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_SampleCreate.Call(
		uintptr(length),
		uintptr(freq),
		uintptr(chans),
		uintptr(max),
		uintptr(flags),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSAMPLE(r1), nil
}

// BASS_SampleFree frees a sample
func BASS_SampleFree(handle HSAMPLE) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SampleSetData sets a sample's data
func BASS_SampleSetData(handle HSAMPLE, buffer uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleSetData.Call(uintptr(handle), buffer)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SampleGetData retrieves a sample's data
func BASS_SampleGetData(handle HSAMPLE, buffer uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleGetData.Call(uintptr(handle), buffer)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SampleGetInfo retrieves information on a sample
func BASS_SampleGetInfo(handle HSAMPLE, info *BASS_SAMPLE) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleGetInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SampleSetInfo sets a sample's info
func BASS_SampleSetInfo(handle HSAMPLE, info *BASS_SAMPLE) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleSetInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_SampleGetChannel creates a sample playback channel
func BASS_SampleGetChannel(handle HSAMPLE, flags uint32) (HCHANNEL, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_SampleGetChannel.Call(uintptr(handle), uintptr(flags))
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HCHANNEL(r1), nil
}

// BASS_SampleGetChannels retrieves the number of existing sample channels
func BASS_SampleGetChannels(handle HSAMPLE, channels uintptr) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_SampleGetChannels.Call(uintptr(handle), channels)
	return uint32(r1)
}

// BASS_SampleStop stops all instances of a sample
func BASS_SampleStop(handle HSAMPLE) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_SampleStop.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// ============================================================================
// Stream functions
// ============================================================================

// BASS_StreamCreate creates a user sample stream
func BASS_StreamCreate(freq, chans, flags uint32, proc uintptr, user uintptr) (HSTREAM, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_StreamCreate.Call(
		uintptr(freq),
		uintptr(chans),
		uintptr(flags),
		proc,
		user,
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSTREAM(r1), nil
}

// BASS_StreamCreateFile creates a stream from a file
func BASS_StreamCreateFile(mem int32, file uintptr, offset, length uint64, flags uint32) (HSTREAM, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_StreamCreateFile.Call(
		uintptr(mem),
		file,
		uintptr(offset),
		uintptr(offset>>32),
		uintptr(length),
		uintptr(length>>32),
		uintptr(flags),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSTREAM(r1), nil
}

// BASS_StreamCreateURL creates a stream from a URL
func BASS_StreamCreateURL(url *byte, offset uint32, flags uint32, proc uintptr, user uintptr) (HSTREAM, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_StreamCreateURL.Call(
		uintptr(unsafe.Pointer(url)),
		uintptr(offset),
		uintptr(flags),
		proc,
		user,
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSTREAM(r1), nil
}

// BASS_StreamCreateFileUser creates a stream using user file procedures
func BASS_StreamCreateFileUser(system, flags uint32, procs *BASS_FILEPROCS, user uintptr) (HSTREAM, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_StreamCreateFileUser.Call(
		uintptr(system),
		uintptr(flags),
		uintptr(unsafe.Pointer(procs)),
		user,
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSTREAM(r1), nil
}

// BASS_StreamFree frees a stream
func BASS_StreamFree(handle HSTREAM) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_StreamFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_StreamGetFilePosition retrieves the file position of a stream
func BASS_StreamGetFilePosition(handle HSTREAM, mode uint32) uint64 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, r2, _ := pBASS_StreamGetFilePosition.Call(uintptr(handle), uintptr(mode))
	return uint64(r1) | (uint64(r2) << 32)
}

// BASS_StreamPutData adds sample data to a "push" stream
func BASS_StreamPutData(handle HSTREAM, buffer uintptr, length uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_StreamPutData.Call(uintptr(handle), buffer, uintptr(length))
	return uint32(r1)
}

// BASS_StreamPutFileData adds file data to a "push" stream
func BASS_StreamPutFileData(handle HSTREAM, buffer uintptr, length uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_StreamPutFileData.Call(uintptr(handle), buffer, uintptr(length))
	return uint32(r1)
}

// ============================================================================
// Music functions
// ============================================================================

// BASS_MusicLoad loads a MOD music file
func BASS_MusicLoad(mem int32, file uintptr, offset, length uint64, flags, freq uint32) (HMUSIC, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_MusicLoad.Call(
		uintptr(mem),
		file,
		uintptr(offset),
		uintptr(offset>>32),
		uintptr(length),
		uintptr(length>>32),
		uintptr(flags),
		uintptr(freq),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HMUSIC(r1), nil
}

// BASS_MusicFree frees a MOD music
func BASS_MusicFree(handle HMUSIC) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_MusicFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// ============================================================================
// Recording functions
// ============================================================================

// BASS_RecordGetDeviceInfo retrieves information on a recording device
func BASS_RecordGetDeviceInfo(device uint32, info *BASS_DEVICEINFO) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordGetDeviceInfo.Call(uintptr(device), uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordInit initializes a recording device
func BASS_RecordInit(device int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordInit.Call(uintptr(device))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordFree frees all resources used by the recording device
func BASS_RecordFree() error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordFree.Call()
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordSetDevice sets the recording device to use for subsequent calls
func BASS_RecordSetDevice(device uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordSetDevice.Call(uintptr(device))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordGetDevice gets the recording device being used
func BASS_RecordGetDevice() uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_RecordGetDevice.Call()
	return uint32(r1)
}

// BASS_RecordGetInfo retrieves information on the recording device being used
func BASS_RecordGetInfo(info *BASS_RECORDINFO) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordGetInfo.Call(uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordSetInput sets the input device
func BASS_RecordSetInput(input int32, flags uint32, volume float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_RecordSetInput.Call(
		uintptr(input),
		uintptr(flags),
		uintptr(*(*uint32)(unsafe.Pointer(&volume))),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_RecordGetInput retrieves the current input device settings
func BASS_RecordGetInput(input int32, volume *float32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_RecordGetInput.Call(uintptr(input), uintptr(unsafe.Pointer(volume)))
	return uint32(r1)
}

// BASS_RecordStart starts recording
func BASS_RecordStart(freq, chans, flags uint32, proc uintptr, user uintptr) (HRECORD, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_RecordStart.Call(
		uintptr(freq),
		uintptr(chans),
		uintptr(flags),
		proc,
		user,
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HRECORD(r1), nil
}

// ============================================================================
// Channel functions (continued in next part due to size)
// ============================================================================

// BASS_ChannelBytes2Seconds translates a byte position into time
func BASS_ChannelBytes2Seconds(handle uint32, pos uint64) float64 {
	if err := checkDLLLoaded(); err != nil {
		return -1
	}
	r1, _, _ := pBASS_ChannelBytes2Seconds.Call(
		uintptr(handle),
		uintptr(pos),
		uintptr(pos>>32),
	)
	return *(*float64)(unsafe.Pointer(&r1))
}

// BASS_ChannelSeconds2Bytes translates time into a byte position
func BASS_ChannelSeconds2Bytes(handle uint32, pos float64) uint64 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, r2, _ := pBASS_ChannelSeconds2Bytes.Call(
		uintptr(handle),
		*(*uintptr)(unsafe.Pointer(&pos)),
	)
	return uint64(r1) | (uint64(r2) << 32)
}

// BASS_ChannelGetDevice retrieves the device that a channel is using
func BASS_ChannelGetDevice(handle uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelGetDevice.Call(uintptr(handle))
	return uint32(r1)
}

// BASS_ChannelSetDevice changes the device that a stream, MOD music or sample is using
func BASS_ChannelSetDevice(handle, device uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSetDevice.Call(uintptr(handle), uintptr(device))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelIsActive checks if a channel is active (playing)
func BASS_ChannelIsActive(handle uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return BASS_ACTIVE_STOPPED
	}
	r1, _, _ := pBASS_ChannelIsActive.Call(uintptr(handle))
	return uint32(r1)
}

// BASS_ChannelGetInfo retrieves information on a channel
func BASS_ChannelGetInfo(handle uint32, info *BASS_CHANNELINFO) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelGetInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(info)))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetTags retrieves tags/headers from a channel
func BASS_ChannelGetTags(handle uint32, tags uint32) uintptr {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelGetTags.Call(uintptr(handle), uintptr(tags))
	return r1
}

// BASS_ChannelFlags modifies and retrieves a channel's flags
func BASS_ChannelFlags(handle, flags, mask uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelFlags.Call(uintptr(handle), uintptr(flags), uintptr(mask))
	return uint32(r1)
}

// BASS_ChannelUpdate updates the playback buffer of a stream or MOD music
func BASS_ChannelUpdate(handle, length uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelUpdate.Call(uintptr(handle), uintptr(length))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelLock locks a stream, MOD music or recording channel to the current thread
func BASS_ChannelLock(handle uint32, lock int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelLock.Call(uintptr(handle), uintptr(lock))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelFree frees a stream, MOD music, or recording channel
func BASS_ChannelFree(handle uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelPlay starts (or resumes) playback of a channel
func BASS_ChannelPlay(handle uint32, restart int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelPlay.Call(uintptr(handle), uintptr(restart))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelStop stops a channel
func BASS_ChannelStop(handle uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelStop.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelPause pauses a channel
func BASS_ChannelPause(handle uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelPause.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSetAttribute sets the value of a channel's attribute
func BASS_ChannelSetAttribute(handle, attrib uint32, value float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSetAttribute.Call(
		uintptr(handle),
		uintptr(attrib),
		uintptr(*(*uint32)(unsafe.Pointer(&value))),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetAttribute retrieves the value of a channel's attribute
func BASS_ChannelGetAttribute(handle, attrib uint32, value *float32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelGetAttribute.Call(
		uintptr(handle),
		uintptr(attrib),
		uintptr(unsafe.Pointer(value)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSlideAttribute slides a channel's attribute from its current value to a new value
func BASS_ChannelSlideAttribute(handle, attrib uint32, value float32, time uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSlideAttribute.Call(
		uintptr(handle),
		uintptr(attrib),
		uintptr(*(*uint32)(unsafe.Pointer(&value))),
		uintptr(time),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelIsSliding checks if an attribute is sliding
func BASS_ChannelIsSliding(handle, attrib uint32) int32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelIsSliding.Call(uintptr(handle), uintptr(attrib))
	return int32(r1)
}

// BASS_ChannelSetAttributeEx sets the value of a channel's attribute (extended version)
func BASS_ChannelSetAttributeEx(handle, attrib uint32, value uintptr, size uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSetAttributeEx.Call(
		uintptr(handle),
		uintptr(attrib),
		value,
		uintptr(size),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetAttributeEx retrieves the value of a channel's attribute (extended version)
func BASS_ChannelGetAttributeEx(handle, attrib uint32, value uintptr, size uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelGetAttributeEx.Call(
		uintptr(handle),
		uintptr(attrib),
		value,
		uintptr(size),
	)
	return uint32(r1)
}

// BASS_ChannelSet3DAttributes sets the 3D attributes of a channel
func BASS_ChannelSet3DAttributes(handle uint32, mode int32, min, max float32, iangle, oangle, outvol int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSet3DAttributes.Call(
		uintptr(handle),
		uintptr(mode),
		uintptr(*(*uint32)(unsafe.Pointer(&min))),
		uintptr(*(*uint32)(unsafe.Pointer(&max))),
		uintptr(iangle),
		uintptr(oangle),
		uintptr(outvol),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGet3DAttributes retrieves the 3D attributes of a channel
func BASS_ChannelGet3DAttributes(handle uint32, mode *int32, min, max *float32, iangle, oangle, outvol *int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelGet3DAttributes.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(mode)),
		uintptr(unsafe.Pointer(min)),
		uintptr(unsafe.Pointer(max)),
		uintptr(unsafe.Pointer(iangle)),
		uintptr(unsafe.Pointer(oangle)),
		uintptr(unsafe.Pointer(outvol)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSet3DPosition sets the 3D position of a channel
func BASS_ChannelSet3DPosition(handle uint32, pos, orient, vel *BASS_3DVECTOR) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSet3DPosition.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(pos)),
		uintptr(unsafe.Pointer(orient)),
		uintptr(unsafe.Pointer(vel)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGet3DPosition retrieves the 3D position of a channel
func BASS_ChannelGet3DPosition(handle uint32, pos, orient, vel *BASS_3DVECTOR) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelGet3DPosition.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(pos)),
		uintptr(unsafe.Pointer(orient)),
		uintptr(unsafe.Pointer(vel)),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetLength retrieves the playback length of a channel
func BASS_ChannelGetLength(handle, mode uint32) uint64 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, r2, _ := pBASS_ChannelGetLength.Call(uintptr(handle), uintptr(mode))
	return uint64(r1) | (uint64(r2) << 32)
}

// BASS_ChannelSetPosition sets the playback position of a channel
func BASS_ChannelSetPosition(handle uint32, pos uint64, mode uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSetPosition.Call(
		uintptr(handle),
		uintptr(pos),
		uintptr(pos>>32),
		uintptr(mode),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetPosition retrieves the playback position of a channel
func BASS_ChannelGetPosition(handle, mode uint32) uint64 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, r2, _ := pBASS_ChannelGetPosition.Call(uintptr(handle), uintptr(mode))
	return uint64(r1) | (uint64(r2) << 32)
}

// BASS_ChannelGetLevel retrieves the level (peak amplitude) of a channel
func BASS_ChannelGetLevel(handle uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelGetLevel.Call(uintptr(handle))
	return uint32(r1)
}

// BASS_ChannelGetLevelEx retrieves the level of a channel (extended version)
func BASS_ChannelGetLevelEx(handle uint32, levels uintptr, length float32, flags uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelGetLevelEx.Call(
		uintptr(handle),
		levels,
		uintptr(*(*uint32)(unsafe.Pointer(&length))),
		uintptr(flags),
	)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelGetData retrieves the sample data (or an FFT representation of it) of a channel
func BASS_ChannelGetData(handle uint32, buffer uintptr, length uint32) uint32 {
	if err := checkDLLLoaded(); err != nil {
		return 0
	}
	r1, _, _ := pBASS_ChannelGetData.Call(uintptr(handle), buffer, uintptr(length))
	return uint32(r1)
}

// BASS_ChannelSetSync sets up a synchronizer on a channel
func BASS_ChannelSetSync(handle, stype uint32, param uint64, proc uintptr, user uintptr) (HSYNC, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_ChannelSetSync.Call(
		uintptr(handle),
		uintptr(stype),
		uintptr(param),
		uintptr(param>>32),
		proc,
		user,
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HSYNC(r1), nil
}

// BASS_ChannelRemoveSync removes a synchronizer from a channel
func BASS_ChannelRemoveSync(handle uint32, sync HSYNC) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelRemoveSync.Call(uintptr(handle), uintptr(sync))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSetLink links two channels together
func BASS_ChannelSetLink(handle, chan2 uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelSetLink.Call(uintptr(handle), uintptr(chan2))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelRemoveLink removes a link between two channels
func BASS_ChannelRemoveLink(handle, chan2 uint32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelRemoveLink.Call(uintptr(handle), uintptr(chan2))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSetDSP sets up a DSP function on a channel
func BASS_ChannelSetDSP(handle uint32, proc uintptr, user uintptr, priority int32) (HDSP, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_ChannelSetDSP.Call(
		uintptr(handle),
		proc,
		user,
		uintptr(priority),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HDSP(r1), nil
}

// BASS_ChannelRemoveDSP removes a DSP function from a channel
func BASS_ChannelRemoveDSP(handle uint32, dsp HDSP) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelRemoveDSP.Call(uintptr(handle), uintptr(dsp))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_ChannelSetFX sets up an effect on a channel
func BASS_ChannelSetFX(handle, etype uint32, priority int32) (HFX, error) {
	if err := checkDLLLoaded(); err != nil {
		return 0, err
	}
	r1, _, _ := pBASS_ChannelSetFX.Call(
		uintptr(handle),
		uintptr(etype),
		uintptr(priority),
	)
	if r1 == 0 {
		return 0, getBASSError()
	}
	return HFX(r1), nil
}

// BASS_ChannelRemoveFX removes an effect from a channel
func BASS_ChannelRemoveFX(handle uint32, fx HFX) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_ChannelRemoveFX.Call(uintptr(handle), uintptr(fx))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// ============================================================================
// FX functions
// ============================================================================

// BASS_FXSetParameters sets the parameters of an effect
func BASS_FXSetParameters(handle HFX, params uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXSetParameters.Call(uintptr(handle), params)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_FXGetParameters retrieves the parameters of an effect
func BASS_FXGetParameters(handle HFX, params uintptr) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXGetParameters.Call(uintptr(handle), params)
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_FXReset resets the state of an effect
func BASS_FXReset(handle HFX) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXReset.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_FXSetPriority sets the priority of an effect
func BASS_FXSetPriority(handle HFX, priority int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXSetPriority.Call(uintptr(handle), uintptr(priority))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_FXSetBypass sets the bypass state of an effect
func BASS_FXSetBypass(handle HFX, bypass int32) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXSetBypass.Call(uintptr(handle), uintptr(bypass))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// BASS_FXFree removes an effect from a channel
func BASS_FXFree(handle HFX) error {
	if err := checkDLLLoaded(); err != nil {
		return err
	}
	r1, _, _ := pBASS_FXFree.Call(uintptr(handle))
	if r1 == 0 {
		return getBASSError()
	}
	return nil
}

// Helper function to convert Go string to *byte for BASS functions
func StringToBytePtr(s string) *byte {
	b := []byte(s)
	b = append(b, 0) // null terminator
	return &b[0]
}

// Helper function to convert *byte to Go string
func BytePtrToString(p *byte) string {
	if p == nil {
		return ""
	}
	var bytes []byte
	for *p != 0 {
		bytes = append(bytes, *p)
		p = (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 1))
	}
	return string(bytes)
}
