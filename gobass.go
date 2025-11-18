package gobass

import (
	"errors"
	"sync"

	"golang.org/x/sys/windows"
)

var (
	// DLL handle and function pointers
	dll     *windows.DLL
	dllPath string
	mu      sync.RWMutex

	// Function pointers (82 functions from bass.h)
	pBASS_GetVersion           *windows.Proc
	pBASS_ErrorGetCode         *windows.Proc
	pBASS_SetConfig            *windows.Proc
	pBASS_GetConfig            *windows.Proc
	pBASS_SetConfigPtr         *windows.Proc
	pBASS_GetConfigPtr         *windows.Proc
	pBASS_GetDeviceInfo        *windows.Proc
	pBASS_Init                 *windows.Proc
	pBASS_Free                 *windows.Proc
	pBASS_SetDevice            *windows.Proc
	pBASS_GetDevice            *windows.Proc
	pBASS_GetInfo              *windows.Proc
	pBASS_Start                *windows.Proc
	pBASS_Stop                 *windows.Proc
	pBASS_Pause                *windows.Proc
	pBASS_Update               *windows.Proc
	pBASS_SetVolume            *windows.Proc
	pBASS_GetVolume            *windows.Proc
	pBASS_PluginLoad           *windows.Proc
	pBASS_PluginFree           *windows.Proc
	pBASS_PluginEnable         *windows.Proc
	pBASS_PluginGetInfo        *windows.Proc
	pBASS_Set3DFactors         *windows.Proc
	pBASS_Get3DFactors         *windows.Proc
	pBASS_Set3DPosition        *windows.Proc
	pBASS_Get3DPosition        *windows.Proc
	pBASS_Apply3D              *windows.Proc
	pBASS_SampleLoad           *windows.Proc
	pBASS_SampleCreate         *windows.Proc
	pBASS_SampleFree           *windows.Proc
	pBASS_SampleSetData        *windows.Proc
	pBASS_SampleGetData        *windows.Proc
	pBASS_SampleGetInfo        *windows.Proc
	pBASS_SampleSetInfo        *windows.Proc
	pBASS_SampleGetChannel     *windows.Proc
	pBASS_SampleGetChannels    *windows.Proc
	pBASS_SampleStop           *windows.Proc
	pBASS_StreamCreate         *windows.Proc
	pBASS_StreamCreateFile     *windows.Proc
	pBASS_StreamCreateURL      *windows.Proc
	pBASS_StreamCreateFileUser *windows.Proc
	pBASS_StreamFree           *windows.Proc
	pBASS_StreamGetFilePosition *windows.Proc
	pBASS_StreamPutData        *windows.Proc
	pBASS_StreamPutFileData    *windows.Proc
	pBASS_MusicLoad            *windows.Proc
	pBASS_MusicFree            *windows.Proc
	pBASS_RecordGetDeviceInfo  *windows.Proc
	pBASS_RecordInit           *windows.Proc
	pBASS_RecordFree           *windows.Proc
	pBASS_RecordSetDevice      *windows.Proc
	pBASS_RecordGetDevice      *windows.Proc
	pBASS_RecordGetInfo        *windows.Proc
	pBASS_RecordSetInput       *windows.Proc
	pBASS_RecordGetInput       *windows.Proc
	pBASS_RecordStart          *windows.Proc
	pBASS_ChannelBytes2Seconds *windows.Proc
	pBASS_ChannelSeconds2Bytes *windows.Proc
	pBASS_ChannelGetDevice     *windows.Proc
	pBASS_ChannelSetDevice     *windows.Proc
	pBASS_ChannelIsActive      *windows.Proc
	pBASS_ChannelGetInfo       *windows.Proc
	pBASS_ChannelGetTags       *windows.Proc
	pBASS_ChannelFlags         *windows.Proc
	pBASS_ChannelUpdate        *windows.Proc
	pBASS_ChannelLock          *windows.Proc
	pBASS_ChannelFree          *windows.Proc
	pBASS_ChannelPlay          *windows.Proc
	pBASS_ChannelStop          *windows.Proc
	pBASS_ChannelPause         *windows.Proc
	pBASS_ChannelSetAttribute  *windows.Proc
	pBASS_ChannelGetAttribute  *windows.Proc
	pBASS_ChannelSlideAttribute *windows.Proc
	pBASS_ChannelIsSliding     *windows.Proc
	pBASS_ChannelSetAttributeEx *windows.Proc
	pBASS_ChannelGetAttributeEx *windows.Proc
	pBASS_ChannelSet3DAttributes *windows.Proc
	pBASS_ChannelGet3DAttributes *windows.Proc
	pBASS_ChannelSet3DPosition *windows.Proc
	pBASS_ChannelGet3DPosition *windows.Proc
	pBASS_ChannelGetLength     *windows.Proc
	pBASS_ChannelSetPosition   *windows.Proc
	pBASS_ChannelGetPosition   *windows.Proc
	pBASS_ChannelGetLevel      *windows.Proc
	pBASS_ChannelGetLevelEx    *windows.Proc
	pBASS_ChannelGetData       *windows.Proc
	pBASS_ChannelSetSync       *windows.Proc
	pBASS_ChannelRemoveSync    *windows.Proc
	pBASS_ChannelSetLink       *windows.Proc
	pBASS_ChannelRemoveLink    *windows.Proc
	pBASS_ChannelSetDSP        *windows.Proc
	pBASS_ChannelRemoveDSP     *windows.Proc
	pBASS_ChannelSetFX         *windows.Proc
	pBASS_ChannelRemoveFX      *windows.Proc
	pBASS_FXSetParameters      *windows.Proc
	pBASS_FXGetParameters      *windows.Proc
	pBASS_FXReset              *windows.Proc
	pBASS_FXSetPriority        *windows.Proc
	pBASS_FXSetBypass          *windows.Proc
	pBASS_FXFree               *windows.Proc
)

var (
	ErrDLLNotLoaded = errors.New("BASS DLL not loaded, call SetDLLPath first")
)

// SetDLLPath loads the BASS DLL from the specified path and initializes all function pointers
func SetDLLPath(path string) error {
	mu.Lock()
	defer mu.Unlock()

	// Load the DLL
	var err error
	dll, err = windows.LoadDLL(path)
	if err != nil {
		return err
	}

	dllPath = path

	// Load all function pointers
	if err := loadProcs(); err != nil {
		dll.Release()
		dll = nil
		dllPath = ""
		return err
	}

	return nil
}

// loadProcs loads all BASS function pointers from the DLL
func loadProcs() error {
	var err error

	// Core functions
	pBASS_GetVersion, err = dll.FindProc("BASS_GetVersion")
	if err != nil {
		return err
	}
	pBASS_ErrorGetCode, err = dll.FindProc("BASS_ErrorGetCode")
	if err != nil {
		return err
	}
	pBASS_SetConfig, err = dll.FindProc("BASS_SetConfig")
	if err != nil {
		return err
	}
	pBASS_GetConfig, err = dll.FindProc("BASS_GetConfig")
	if err != nil {
		return err
	}
	pBASS_SetConfigPtr, err = dll.FindProc("BASS_SetConfigPtr")
	if err != nil {
		return err
	}
	pBASS_GetConfigPtr, err = dll.FindProc("BASS_GetConfigPtr")
	if err != nil {
		return err
	}
	pBASS_GetDeviceInfo, err = dll.FindProc("BASS_GetDeviceInfo")
	if err != nil {
		return err
	}
	pBASS_Init, err = dll.FindProc("BASS_Init")
	if err != nil {
		return err
	}
	pBASS_Free, err = dll.FindProc("BASS_Free")
	if err != nil {
		return err
	}
	pBASS_SetDevice, err = dll.FindProc("BASS_SetDevice")
	if err != nil {
		return err
	}
	pBASS_GetDevice, err = dll.FindProc("BASS_GetDevice")
	if err != nil {
		return err
	}
	pBASS_GetInfo, err = dll.FindProc("BASS_GetInfo")
	if err != nil {
		return err
	}
	pBASS_Start, err = dll.FindProc("BASS_Start")
	if err != nil {
		return err
	}
	pBASS_Stop, err = dll.FindProc("BASS_Stop")
	if err != nil {
		return err
	}
	pBASS_Pause, err = dll.FindProc("BASS_Pause")
	if err != nil {
		return err
	}
	pBASS_Update, err = dll.FindProc("BASS_Update")
	if err != nil {
		return err
	}
	pBASS_SetVolume, err = dll.FindProc("BASS_SetVolume")
	if err != nil {
		return err
	}
	pBASS_GetVolume, err = dll.FindProc("BASS_GetVolume")
	if err != nil {
		return err
	}

	// Plugin functions
	pBASS_PluginLoad, err = dll.FindProc("BASS_PluginLoad")
	if err != nil {
		return err
	}
	pBASS_PluginFree, err = dll.FindProc("BASS_PluginFree")
	if err != nil {
		return err
	}
	pBASS_PluginEnable, err = dll.FindProc("BASS_PluginEnable")
	if err != nil {
		return err
	}
	pBASS_PluginGetInfo, err = dll.FindProc("BASS_PluginGetInfo")
	if err != nil {
		return err
	}

	// 3D functions
	pBASS_Set3DFactors, err = dll.FindProc("BASS_Set3DFactors")
	if err != nil {
		return err
	}
	pBASS_Get3DFactors, err = dll.FindProc("BASS_Get3DFactors")
	if err != nil {
		return err
	}
	pBASS_Set3DPosition, err = dll.FindProc("BASS_Set3DPosition")
	if err != nil {
		return err
	}
	pBASS_Get3DPosition, err = dll.FindProc("BASS_Get3DPosition")
	if err != nil {
		return err
	}
	pBASS_Apply3D, err = dll.FindProc("BASS_Apply3D")
	if err != nil {
		return err
	}

	// Sample functions
	pBASS_SampleLoad, err = dll.FindProc("BASS_SampleLoad")
	if err != nil {
		return err
	}
	pBASS_SampleCreate, err = dll.FindProc("BASS_SampleCreate")
	if err != nil {
		return err
	}
	pBASS_SampleFree, err = dll.FindProc("BASS_SampleFree")
	if err != nil {
		return err
	}
	pBASS_SampleSetData, err = dll.FindProc("BASS_SampleSetData")
	if err != nil {
		return err
	}
	pBASS_SampleGetData, err = dll.FindProc("BASS_SampleGetData")
	if err != nil {
		return err
	}
	pBASS_SampleGetInfo, err = dll.FindProc("BASS_SampleGetInfo")
	if err != nil {
		return err
	}
	pBASS_SampleSetInfo, err = dll.FindProc("BASS_SampleSetInfo")
	if err != nil {
		return err
	}
	pBASS_SampleGetChannel, err = dll.FindProc("BASS_SampleGetChannel")
	if err != nil {
		return err
	}
	pBASS_SampleGetChannels, err = dll.FindProc("BASS_SampleGetChannels")
	if err != nil {
		return err
	}
	pBASS_SampleStop, err = dll.FindProc("BASS_SampleStop")
	if err != nil {
		return err
	}

	// Stream functions
	pBASS_StreamCreate, err = dll.FindProc("BASS_StreamCreate")
	if err != nil {
		return err
	}
	pBASS_StreamCreateFile, err = dll.FindProc("BASS_StreamCreateFile")
	if err != nil {
		return err
	}
	pBASS_StreamCreateURL, err = dll.FindProc("BASS_StreamCreateURL")
	if err != nil {
		return err
	}
	pBASS_StreamCreateFileUser, err = dll.FindProc("BASS_StreamCreateFileUser")
	if err != nil {
		return err
	}
	pBASS_StreamFree, err = dll.FindProc("BASS_StreamFree")
	if err != nil {
		return err
	}
	pBASS_StreamGetFilePosition, err = dll.FindProc("BASS_StreamGetFilePosition")
	if err != nil {
		return err
	}
	pBASS_StreamPutData, err = dll.FindProc("BASS_StreamPutData")
	if err != nil {
		return err
	}
	pBASS_StreamPutFileData, err = dll.FindProc("BASS_StreamPutFileData")
	if err != nil {
		return err
	}

	// Music functions
	pBASS_MusicLoad, err = dll.FindProc("BASS_MusicLoad")
	if err != nil {
		return err
	}
	pBASS_MusicFree, err = dll.FindProc("BASS_MusicFree")
	if err != nil {
		return err
	}

	// Recording functions
	pBASS_RecordGetDeviceInfo, err = dll.FindProc("BASS_RecordGetDeviceInfo")
	if err != nil {
		return err
	}
	pBASS_RecordInit, err = dll.FindProc("BASS_RecordInit")
	if err != nil {
		return err
	}
	pBASS_RecordFree, err = dll.FindProc("BASS_RecordFree")
	if err != nil {
		return err
	}
	pBASS_RecordSetDevice, err = dll.FindProc("BASS_RecordSetDevice")
	if err != nil {
		return err
	}
	pBASS_RecordGetDevice, err = dll.FindProc("BASS_RecordGetDevice")
	if err != nil {
		return err
	}
	pBASS_RecordGetInfo, err = dll.FindProc("BASS_RecordGetInfo")
	if err != nil {
		return err
	}
	pBASS_RecordSetInput, err = dll.FindProc("BASS_RecordSetInput")
	if err != nil {
		return err
	}
	pBASS_RecordGetInput, err = dll.FindProc("BASS_RecordGetInput")
	if err != nil {
		return err
	}
	pBASS_RecordStart, err = dll.FindProc("BASS_RecordStart")
	if err != nil {
		return err
	}

	// Channel functions
	pBASS_ChannelBytes2Seconds, err = dll.FindProc("BASS_ChannelBytes2Seconds")
	if err != nil {
		return err
	}
	pBASS_ChannelSeconds2Bytes, err = dll.FindProc("BASS_ChannelSeconds2Bytes")
	if err != nil {
		return err
	}
	pBASS_ChannelGetDevice, err = dll.FindProc("BASS_ChannelGetDevice")
	if err != nil {
		return err
	}
	pBASS_ChannelSetDevice, err = dll.FindProc("BASS_ChannelSetDevice")
	if err != nil {
		return err
	}
	pBASS_ChannelIsActive, err = dll.FindProc("BASS_ChannelIsActive")
	if err != nil {
		return err
	}
	pBASS_ChannelGetInfo, err = dll.FindProc("BASS_ChannelGetInfo")
	if err != nil {
		return err
	}
	pBASS_ChannelGetTags, err = dll.FindProc("BASS_ChannelGetTags")
	if err != nil {
		return err
	}
	pBASS_ChannelFlags, err = dll.FindProc("BASS_ChannelFlags")
	if err != nil {
		return err
	}
	pBASS_ChannelUpdate, err = dll.FindProc("BASS_ChannelUpdate")
	if err != nil {
		return err
	}
	pBASS_ChannelLock, err = dll.FindProc("BASS_ChannelLock")
	if err != nil {
		return err
	}
	pBASS_ChannelFree, err = dll.FindProc("BASS_ChannelFree")
	if err != nil {
		return err
	}
	pBASS_ChannelPlay, err = dll.FindProc("BASS_ChannelPlay")
	if err != nil {
		return err
	}
	pBASS_ChannelStop, err = dll.FindProc("BASS_ChannelStop")
	if err != nil {
		return err
	}
	pBASS_ChannelPause, err = dll.FindProc("BASS_ChannelPause")
	if err != nil {
		return err
	}
	pBASS_ChannelSetAttribute, err = dll.FindProc("BASS_ChannelSetAttribute")
	if err != nil {
		return err
	}
	pBASS_ChannelGetAttribute, err = dll.FindProc("BASS_ChannelGetAttribute")
	if err != nil {
		return err
	}
	pBASS_ChannelSlideAttribute, err = dll.FindProc("BASS_ChannelSlideAttribute")
	if err != nil {
		return err
	}
	pBASS_ChannelIsSliding, err = dll.FindProc("BASS_ChannelIsSliding")
	if err != nil {
		return err
	}
	pBASS_ChannelSetAttributeEx, err = dll.FindProc("BASS_ChannelSetAttributeEx")
	if err != nil {
		return err
	}
	pBASS_ChannelGetAttributeEx, err = dll.FindProc("BASS_ChannelGetAttributeEx")
	if err != nil {
		return err
	}
	pBASS_ChannelSet3DAttributes, err = dll.FindProc("BASS_ChannelSet3DAttributes")
	if err != nil {
		return err
	}
	pBASS_ChannelGet3DAttributes, err = dll.FindProc("BASS_ChannelGet3DAttributes")
	if err != nil {
		return err
	}
	pBASS_ChannelSet3DPosition, err = dll.FindProc("BASS_ChannelSet3DPosition")
	if err != nil {
		return err
	}
	pBASS_ChannelGet3DPosition, err = dll.FindProc("BASS_ChannelGet3DPosition")
	if err != nil {
		return err
	}
	pBASS_ChannelGetLength, err = dll.FindProc("BASS_ChannelGetLength")
	if err != nil {
		return err
	}
	pBASS_ChannelSetPosition, err = dll.FindProc("BASS_ChannelSetPosition")
	if err != nil {
		return err
	}
	pBASS_ChannelGetPosition, err = dll.FindProc("BASS_ChannelGetPosition")
	if err != nil {
		return err
	}
	pBASS_ChannelGetLevel, err = dll.FindProc("BASS_ChannelGetLevel")
	if err != nil {
		return err
	}
	pBASS_ChannelGetLevelEx, err = dll.FindProc("BASS_ChannelGetLevelEx")
	if err != nil {
		return err
	}
	pBASS_ChannelGetData, err = dll.FindProc("BASS_ChannelGetData")
	if err != nil {
		return err
	}
	pBASS_ChannelSetSync, err = dll.FindProc("BASS_ChannelSetSync")
	if err != nil {
		return err
	}
	pBASS_ChannelRemoveSync, err = dll.FindProc("BASS_ChannelRemoveSync")
	if err != nil {
		return err
	}
	pBASS_ChannelSetLink, err = dll.FindProc("BASS_ChannelSetLink")
	if err != nil {
		return err
	}
	pBASS_ChannelRemoveLink, err = dll.FindProc("BASS_ChannelRemoveLink")
	if err != nil {
		return err
	}
	pBASS_ChannelSetDSP, err = dll.FindProc("BASS_ChannelSetDSP")
	if err != nil {
		return err
	}
	pBASS_ChannelRemoveDSP, err = dll.FindProc("BASS_ChannelRemoveDSP")
	if err != nil {
		return err
	}
	pBASS_ChannelSetFX, err = dll.FindProc("BASS_ChannelSetFX")
	if err != nil {
		return err
	}
	pBASS_ChannelRemoveFX, err = dll.FindProc("BASS_ChannelRemoveFX")
	if err != nil {
		return err
	}

	// FX functions
	pBASS_FXSetParameters, err = dll.FindProc("BASS_FXSetParameters")
	if err != nil {
		return err
	}
	pBASS_FXGetParameters, err = dll.FindProc("BASS_FXGetParameters")
	if err != nil {
		return err
	}
	pBASS_FXReset, err = dll.FindProc("BASS_FXReset")
	if err != nil {
		return err
	}
	pBASS_FXSetPriority, err = dll.FindProc("BASS_FXSetPriority")
	if err != nil {
		return err
	}
	pBASS_FXSetBypass, err = dll.FindProc("BASS_FXSetBypass")
	if err != nil {
		return err
	}
	pBASS_FXFree, err = dll.FindProc("BASS_FXFree")
	if err != nil {
		return err
	}

	return nil
}

// isDLLLoaded checks if the BASS DLL is loaded
func isDLLLoaded() bool {
	mu.RLock()
	defer mu.RUnlock()
	return dll != nil
}

// checkDLLLoaded returns an error if the DLL is not loaded
func checkDLLLoaded() error {
	if !isDLLLoaded() {
		return ErrDLLNotLoaded
	}
	return nil
}
