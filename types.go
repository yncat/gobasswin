package gobass

// Handle types
type (
	HMUSIC  uint32 // MOD music handle
	HSAMPLE uint32 // Sample handle
	HCHANNEL uint32 // Sample playback handle
	HSTREAM uint32 // Stream handle
	HRECORD uint32 // Recording handle
	HSYNC   uint32 // Synchronizer handle
	HDSP    uint32 // DSP handle
	HFX     uint32 // Effect handle
	HPLUGIN uint32 // Plugin handle
)

// BASS_DEVICEINFO structure
type BASS_DEVICEINFO struct {
	Name   *byte  // Device name
	Driver *byte  // Driver
	Flags  uint32 // Device flags
}

// BASS_INFO structure
type BASS_INFO struct {
	Flags     uint32    // Device capabilities (DSCAPS_xxx flags)
	Reserved  [7]uint32 // Reserved
	MinBuf    uint32    // Recommended minimum buffer length in ms
	DsVer     uint32    // DirectSound version
	Latency   uint32    // Average delay before start of playback
	InitFlags uint32    // BASS_Init flags parameter
	Speakers  uint32    // Number of speakers available
	Freq      uint32    // Current output rate
}

// BASS_RECORDINFO structure
type BASS_RECORDINFO struct {
	Flags    uint32 // Device capabilities (DSCCAPS_xxx flags)
	Formats  uint32 // Supported formats (in low word) and number of channels (in high word)
	Inputs   uint32 // Number of inputs
	SingleIn int32  // TRUE = only 1 input can be set at a time (BOOL)
	Freq     uint32 // Current input rate
}

// BASS_SAMPLE structure
type BASS_SAMPLE struct {
	Freq     uint32     // Default playback rate
	Volume   float32    // Default volume (0-1)
	Pan      float32    // Default pan (-1=left, 0=middle, 1=right)
	Flags    uint32     // BASS_SAMPLE_xxx flags
	Length   uint32     // Length (in bytes)
	Max      uint32     // Maximum simultaneous playbacks
	OrigRes  uint32     // Original resolution
	Chans    uint32     // Number of channels
	MinGap   uint32     // Minimum gap (ms) between creating channels
	Mode3D   uint32     // BASS_3DMODE_xxx mode
	MinDist  float32    // Minimum distance
	MaxDist  float32    // Maximum distance
	IAngle   uint32     // Angle of inside projection cone
	OAngle   uint32     // Angle of outside projection cone
	OutVol   float32    // Delta-volume outside the projection cone
	Reserved [2]uint32  // Reserved
}

// BASS_CHANNELINFO structure
type BASS_CHANNELINFO struct {
	Freq     uint32   // Default playback rate
	Chans    uint32   // Channels
	Flags    uint32   // BASS_SAMPLE/STREAM/MUSIC/SPEAKER flags
	CType    uint32   // Type of channel
	OrigRes  uint32   // Original resolution
	Plugin   HPLUGIN  // Plugin handle
	Sample   HSAMPLE  // Sample handle
	Filename *byte    // Filename
}

// BASS_PLUGININFO structure
type BASS_PLUGININFO struct {
	Version     uint32              // Version (same form as BASS_GetVersion)
	FormatCount uint32              // Number of formats
	Formats     *BASS_PLUGINFORMAT  // Formats
}

// BASS_PLUGINFORMAT structure
type BASS_PLUGINFORMAT struct {
	CType uint32 // Channel type
	Name  *byte  // Format description
	Exts  *byte  // File extension filter (*.ext1;*.ext2;etc...)
}

// BASS_3DVECTOR structure
type BASS_3DVECTOR struct {
	X float32 // +=right, -=left
	Y float32 // +=up, -=down
	Z float32 // +=front, -=behind
}

// BASS_FILEPROCS structure
type BASS_FILEPROCS struct {
	Close  uintptr // FILECLOSEPROC
	Length uintptr // FILELENPROC
	Read   uintptr // FILEREADPROC
	Seek   uintptr // FILESEEKPROC
}

// Device setup flags (BASS_Init)
const (
	BASS_DEVICE_8BITS       = 0x1      // Use 8 bit resolution, else 16 bit
	BASS_DEVICE_MONO        = 0x2      // Use mono, else stereo
	BASS_DEVICE_3D          = 0x4      // Enable 3D functionality
	BASS_DEVICE_16BITS      = 0x8      // Use 16 bit resolution, else 8 bit
	BASS_DEVICE_REINIT      = 0x80     // Reinitialize
	BASS_DEVICE_LATENCY     = 0x100    // Calculate device latency (BASS_INFO struct)
	BASS_DEVICE_CPSPEAKERS  = 0x400    // Detect speakers via Windows control panel
	BASS_DEVICE_SPEAKERS    = 0x800    // Force enabling of speaker assignment
	BASS_DEVICE_NOSPEAKER   = 0x1000   // Ignore speaker arrangement
	BASS_DEVICE_DMIX        = 0x2000   // Use ALSA "dmix" plugin
	BASS_DEVICE_FREQ        = 0x4000   // Set device sample rate
	BASS_DEVICE_STEREO      = 0x8000   // Limit output to stereo
	BASS_DEVICE_HOG         = 0x10000  // Hog/exclusive mode
	BASS_DEVICE_AUDIOTRACK  = 0x20000  // Use AudioTrack output
	BASS_DEVICE_DSOUND      = 0x40000  // Use DirectSound output
	BASS_DEVICE_SOFTWARE    = 0x80000  // Disable hardware/fastpath output
)

// BASS_DEVICEINFO flags
const (
	BASS_DEVICE_ENABLED     = 0x1
	BASS_DEVICE_DEFAULT     = 0x2
	BASS_DEVICE_INIT        = 0x4
	BASS_DEVICE_LOOPBACK    = 0x8
	BASS_DEVICE_DEFAULTCOM  = 0x80
)

// Sample info flags
const (
	BASS_SAMPLE_8BITS       = 0x1      // 8 bit
	BASS_SAMPLE_FLOAT       = 0x100    // 32 bit floating-point
	BASS_SAMPLE_MONO        = 0x2      // Mono
	BASS_SAMPLE_LOOP        = 0x4      // Looped
	BASS_SAMPLE_3D          = 0x8      // 3D functionality
	BASS_SAMPLE_SOFTWARE    = 0x10     // Not using hardware mixing
	BASS_SAMPLE_MUTEMAX     = 0x20     // Mute at max distance (3D only)
	BASS_SAMPLE_VAM         = 0x40     // DX7 voice allocation & management
	BASS_SAMPLE_FX          = 0x80     // Old implementation of DX8 effects
	BASS_SAMPLE_OVER_VOL    = 0x10000  // Override lowest volume
	BASS_SAMPLE_OVER_POS    = 0x20000  // Override longest playing
	BASS_SAMPLE_OVER_DIST   = 0x30000  // Override furthest from listener (3D only)
)

// Stream flags
const (
	BASS_STREAM_PRESCAN     = 0x20000  // Enable pin-point seeking/length (MP3/MP2/MP1)
	BASS_STREAM_AUTOFREE    = 0x40000  // Automatically free the stream when it stops/ends
	BASS_STREAM_RESTRATE    = 0x80000  // Restrict the download rate of internet file streams
	BASS_STREAM_BLOCK       = 0x100000 // Download/play internet file stream in small blocks
	BASS_STREAM_DECODE      = 0x200000 // Don't play the stream, only decode (BASS_ChannelGetData)
	BASS_STREAM_STATUS      = 0x800000 // Give server status info (HTTP/ICY tags) in DOWNLOADPROC
)

// Music flags
const (
	BASS_MUSIC_FLOAT        = 0x100    // 32 bit floating-point
	BASS_MUSIC_MONO         = 0x2      // Force mono mixing (less CPU usage)
	BASS_MUSIC_LOOP         = 0x4      // Use loop points
	BASS_MUSIC_3D           = 0x8      // Enable 3D functionality
	BASS_MUSIC_FX           = 0x80     // Enable old implementation of DX8 effects
	BASS_MUSIC_AUTOFREE     = 0x40000  // Automatically free the music when it stops/ends
	BASS_MUSIC_DECODE       = 0x200000 // Don't play the music, only decode (BASS_ChannelGetData)
	BASS_MUSIC_PRESCAN      = 0x20000  // Calculate playback length
	BASS_MUSIC_CALCLEN      = 0x20000  // Calculate playback length (BASS_MUSIC_PRESCAN)
	BASS_MUSIC_RAMP         = 0x200    // Normal ramping
	BASS_MUSIC_RAMPS        = 0x400    // Sensitive ramping
	BASS_MUSIC_SURROUND     = 0x800    // Surround sound
	BASS_MUSIC_SURROUND2    = 0x1000   // Surround sound (mode 2)
	BASS_MUSIC_FT2PAN       = 0x2000   // Apply FastTracker 2 panning to XM files
	BASS_MUSIC_FT2MOD       = 0x2000   // Play .MOD as FastTracker 2 does
	BASS_MUSIC_PT1MOD       = 0x4000   // Play .MOD as ProTracker 1 does
	BASS_MUSIC_NONINTER     = 0x10000  // Non-interpolated sample mixing
	BASS_MUSIC_SINCINTER    = 0x800000 // Sinc interpolated sample mixing
	BASS_MUSIC_POSRESET     = 0x8000   // Stop all notes when moving position
	BASS_MUSIC_POSRESETEX   = 0x400000 // Stop all notes and reset bpm/etc when moving position
	BASS_MUSIC_STOPBACK     = 0x80000  // Stop the music on a backwards jump effect
	BASS_MUSIC_NOSAMPLE     = 0x100000 // Don't load the samples
)

// Speaker assignment flags
const (
	BASS_SPEAKER_FRONT      = 0x1000000  // Front speakers
	BASS_SPEAKER_REAR       = 0x2000000  // Rear/side speakers
	BASS_SPEAKER_CENLFE     = 0x3000000  // Center & LFE speakers (5.1)
	BASS_SPEAKER_REAR2      = 0x4000000  // Rear center speakers (7.1)
	BASS_SPEAKER_N          = func(n uint32) uint32 { return n << 24 }
	BASS_SPEAKER_LEFT       = 0x10000000 // Modifier: left
	BASS_SPEAKER_RIGHT      = 0x20000000 // Modifier: right
	BASS_SPEAKER_FRONTLEFT  = BASS_SPEAKER_FRONT | BASS_SPEAKER_LEFT
	BASS_SPEAKER_FRONTRIGHT = BASS_SPEAKER_FRONT | BASS_SPEAKER_RIGHT
	BASS_SPEAKER_REARLEFT   = BASS_SPEAKER_REAR | BASS_SPEAKER_LEFT
	BASS_SPEAKER_REARRIGHT  = BASS_SPEAKER_REAR | BASS_SPEAKER_RIGHT
	BASS_SPEAKER_CENTER     = BASS_SPEAKER_CENLFE | BASS_SPEAKER_LEFT
	BASS_SPEAKER_LFE        = BASS_SPEAKER_CENLFE | BASS_SPEAKER_RIGHT
	BASS_SPEAKER_REAR2LEFT  = BASS_SPEAKER_REAR2 | BASS_SPEAKER_LEFT
	BASS_SPEAKER_REAR2RIGHT = BASS_SPEAKER_REAR2 | BASS_SPEAKER_RIGHT
)

// BASS_StreamCreateFile/User/URL flags
const (
	BASS_UNICODE            = 0x80000000
	BASS_RECORD_PAUSE       = 0x8000 // Start recording paused
)

// BASS_ChannelIsActive return values
const (
	BASS_ACTIVE_STOPPED = 0
	BASS_ACTIVE_PLAYING = 1
	BASS_ACTIVE_STALLED = 2
	BASS_ACTIVE_PAUSED  = 3
	BASS_ACTIVE_PAUSED_DEVICE = 4
)

// Channel attributes
const (
	BASS_ATTRIB_FREQ                  = 1
	BASS_ATTRIB_VOL                   = 2
	BASS_ATTRIB_PAN                   = 3
	BASS_ATTRIB_EAXMIX                = 4
	BASS_ATTRIB_NOBUFFER              = 5
	BASS_ATTRIB_VBR                   = 6
	BASS_ATTRIB_CPU                   = 7
	BASS_ATTRIB_SRC                   = 8
	BASS_ATTRIB_NET_RESUME            = 9
	BASS_ATTRIB_SCANINFO              = 10
	BASS_ATTRIB_NORAMP                = 11
	BASS_ATTRIB_BITRATE               = 12
	BASS_ATTRIB_BUFFER                = 13
	BASS_ATTRIB_GRANULE               = 14
	BASS_ATTRIB_USER                  = 15
	BASS_ATTRIB_TAIL                  = 16
	BASS_ATTRIB_PUSH_LIMIT            = 17
	BASS_ATTRIB_DOWNLOADPROC          = 18
	BASS_ATTRIB_VOLDSP                = 19
	BASS_ATTRIB_VOLDSP_PRIORITY       = 20
	BASS_ATTRIB_MUSIC_AMPLIFY         = 0x100
	BASS_ATTRIB_MUSIC_PANSEP          = 0x101
	BASS_ATTRIB_MUSIC_PSCALER         = 0x102
	BASS_ATTRIB_MUSIC_BPM             = 0x103
	BASS_ATTRIB_MUSIC_SPEED           = 0x104
	BASS_ATTRIB_MUSIC_VOL_GLOBAL      = 0x105
	BASS_ATTRIB_MUSIC_ACTIVE          = 0x106
	BASS_ATTRIB_MUSIC_VOL_CHAN        = 0x200 // + channel #
	BASS_ATTRIB_MUSIC_VOL_INST        = 0x300 // + instrument #
)

// BASS_ChannelGetData flags
const (
	BASS_DATA_AVAILABLE    = 0          // Query how much data is buffered
	BASS_DATA_NOREMOVE     = 0x10000000 // Flag: return without removing data
	BASS_DATA_FIXED        = 0x20000000 // Flag: return 8.24 fixed-point data
	BASS_DATA_FLOAT        = 0x40000000 // Flag: return floating-point sample data
	BASS_DATA_FFT256       = 0x80000000 // 256 sample FFT
	BASS_DATA_FFT512       = 0x80000001 // 512 FFT
	BASS_DATA_FFT1024      = 0x80000002 // 1024 FFT
	BASS_DATA_FFT2048      = 0x80000003 // 2048 FFT
	BASS_DATA_FFT4096      = 0x80000004 // 4096 FFT
	BASS_DATA_FFT8192      = 0x80000005 // 8192 FFT
	BASS_DATA_FFT16384     = 0x80000006 // 16384 FFT
	BASS_DATA_FFT32768     = 0x80000007 // 32768 FFT
	BASS_DATA_FFT_INDIVIDUAL = 0x10    // FFT flag: FFT for each channel, else all combined
	BASS_DATA_FFT_NOWINDOW = 0x20      // FFT flag: no Hanning window
	BASS_DATA_FFT_REMOVEDC = 0x40      // FFT flag: pre-remove DC bias
	BASS_DATA_FFT_COMPLEX  = 0x80      // FFT flag: return complex data
	BASS_DATA_FFT_NYQUIST  = 0x100     // FFT flag: return extra Nyquist value
)

// BASS_ChannelGetTags types
const (
	BASS_TAG_ID3           = 0  // ID3v1 tags (128 byte block)
	BASS_TAG_ID3V2         = 1  // ID3v2 tags (variable length)
	BASS_TAG_OGG           = 2  // OGG comments
	BASS_TAG_HTTP          = 3  // HTTP headers
	BASS_TAG_ICY           = 4  // ICY headers
	BASS_TAG_META          = 5  // ICY metadata
	BASS_TAG_APE           = 6  // APE tags
	BASS_TAG_MP4           = 7  // MP4/iTunes metadata
	BASS_TAG_WMA           = 8  // WMA tags
	BASS_TAG_VENDOR        = 9  // OGG encoder
	BASS_TAG_LYRICS3       = 10 // Lyrics3 tags
	BASS_TAG_CA_CODEC      = 11 // CoreAudio codec info
	BASS_TAG_MF            = 13 // Media Foundation tags
	BASS_TAG_WAVEFORMAT    = 14 // WAVE format
	BASS_TAG_AM_NAME       = 16 // Android Media codec name
	BASS_TAG_ID3V2_2       = 17 // ID3v2 tags (2nd block)
	BASS_TAG_AM_MIME       = 18 // Android Media MIME type
	BASS_TAG_LOCATION      = 19 // Redirected URL
	BASS_TAG_RIFF_INFO     = 0x100 // RIFF "INFO" tags
	BASS_TAG_RIFF_BEXT     = 0x101 // RIFF/BWF "bext" tags
	BASS_TAG_RIFF_CART     = 0x102 // RIFF/BWF "cart" tags
	BASS_TAG_RIFF_DISP     = 0x103 // RIFF "DISP" text tag
	BASS_TAG_RIFF_CUE      = 0x104 // RIFF "cue " chunk
	BASS_TAG_RIFF_SMPL     = 0x105 // RIFF "smpl" chunk
	BASS_TAG_APE_BINARY    = 0x1000 // + index #, binary APE tag
	BASS_TAG_MUSIC_NAME    = 0x10000 // MOD music name
	BASS_TAG_MUSIC_MESSAGE = 0x10001 // MOD message
	BASS_TAG_MUSIC_ORDERS  = 0x10002 // MOD order list
	BASS_TAG_MUSIC_AUTH    = 0x10003 // MOD author
	BASS_TAG_MUSIC_INST    = 0x10100 // + instrument #, MOD instrument name
	BASS_TAG_MUSIC_SAMPLE  = 0x10300 // + sample #, MOD sample name
)

// BASS_ChannelGetLength/GetPosition/SetPosition modes
const (
	BASS_POS_BYTE           = 0      // Byte position
	BASS_POS_MUSIC_ORDER    = 1      // Order.row position, MAKELONG(order,row)
	BASS_POS_OGG            = 3      // OGG bitstream number
	BASS_POS_END            = 0x10   // Trimmed end position
	BASS_POS_LOOP           = 0x11   // Loop start position
	BASS_POS_FLUSH          = 0x1000000 // Flag: flush decoder/FX buffers
	BASS_POS_RESET          = 0x2000000 // Flag: reset user file buffers
	BASS_POS_RELATIVE       = 0x4000000 // Flag: seek relative to current position
	BASS_POS_INEXACT        = 0x8000000 // Flag: allow seeking to inexact position
	BASS_POS_DECODE         = 0x10000000 // Flag: get the decoding (not playing) position
	BASS_POS_DECODETO       = 0x20000000 // Flag: decode to the position instead of seeking
	BASS_POS_SCAN           = 0x40000000 // Flag: scan to the position
)

// BASS_ChannelSetSync types
const (
	BASS_SYNC_POS           = 0
	BASS_SYNC_END           = 2
	BASS_SYNC_META          = 4
	BASS_SYNC_SLIDE         = 5
	BASS_SYNC_STALL         = 6
	BASS_SYNC_DOWNLOAD      = 7
	BASS_SYNC_FREE          = 8
	BASS_SYNC_SETPOS        = 9
	BASS_SYNC_MUSICPOS      = 10
	BASS_SYNC_MUSICINST     = 1
	BASS_SYNC_MUSICFX       = 3
	BASS_SYNC_OGG_CHANGE    = 12
	BASS_SYNC_DEV_FAIL      = 14
	BASS_SYNC_DEV_FORMAT    = 15
	BASS_SYNC_THREAD        = 0x20000000 // Flag: call sync in other thread
	BASS_SYNC_MIXTIME       = 0x40000000 // Flag: sync at mixtime, else at playtime
	BASS_SYNC_ONETIME       = 0x80000000 // Flag: sync only once, else continuously
)

// BASS_ChannelSetDSP priority
const (
	BASS_DX8_PHASE_NEG_180 = 0
	BASS_DX8_PHASE_NEG_90  = 1
	BASS_DX8_PHASE_ZERO    = 2
	BASS_DX8_PHASE_90      = 3
	BASS_DX8_PHASE_180     = 4
)

// BASS_RecordSetInput flags
const (
	BASS_INPUT_OFF    = 0x10000
	BASS_INPUT_ON     = 0x20000
	BASS_INPUT_TYPE_MASK    = 0xff000000
	BASS_INPUT_TYPE_UNDEF   = 0x00000000
	BASS_INPUT_TYPE_DIGITAL = 0x01000000
	BASS_INPUT_TYPE_LINE    = 0x02000000
	BASS_INPUT_TYPE_MIC     = 0x03000000
	BASS_INPUT_TYPE_SYNTH   = 0x04000000
	BASS_INPUT_TYPE_CD      = 0x05000000
	BASS_INPUT_TYPE_PHONE   = 0x06000000
	BASS_INPUT_TYPE_SPEAKER = 0x07000000
	BASS_INPUT_TYPE_WAVE    = 0x08000000
	BASS_INPUT_TYPE_AUX     = 0x09000000
	BASS_INPUT_TYPE_ANALOG  = 0x0a000000
)

// BASS_Set3DAlgorithm modes
const (
	BASS_3DALG_DEFAULT = 0
	BASS_3DALG_OFF     = 1
	BASS_3DALG_FULL    = 2
	BASS_3DALG_LIGHT   = 3
)

// 3D channel modes
const (
	BASS_3DMODE_NORMAL    = 0 // Normal 3D processing
	BASS_3DMODE_RELATIVE  = 1 // Position is relative to the listener
	BASS_3DMODE_OFF       = 2 // No 3D processing
)

// BASS_StreamPutFileData options
const (
	BASS_FILEDATA_END = 0 // End & close the file
)

// BASS_StreamGetFilePosition modes
const (
	BASS_FILEPOS_CURRENT    = 0
	BASS_FILEPOS_DECODE     = BASS_FILEPOS_CURRENT
	BASS_FILEPOS_DOWNLOAD   = 1
	BASS_FILEPOS_END        = 2
	BASS_FILEPOS_START      = 3
	BASS_FILEPOS_CONNECTED  = 4
	BASS_FILEPOS_BUFFER     = 5
	BASS_FILEPOS_SOCKET     = 6
	BASS_FILEPOS_ASYNCBUF   = 7
	BASS_FILEPOS_SIZE       = 8
	BASS_FILEPOS_BUFFERING  = 9
	BASS_FILEPOS_AVAILABLE  = 10
)

// BASS_ChannelSetFX effect types
const (
	BASS_FX_DX8_CHORUS      = 0
	BASS_FX_DX8_COMPRESSOR  = 1
	BASS_FX_DX8_DISTORTION  = 2
	BASS_FX_DX8_ECHO        = 3
	BASS_FX_DX8_FLANGER     = 4
	BASS_FX_DX8_GARGLE      = 5
	BASS_FX_DX8_I3DL2REVERB = 6
	BASS_FX_DX8_PARAMEQ     = 7
	BASS_FX_DX8_REVERB      = 8
	BASS_FX_VOLUME          = 9
)

// BASS_FX_VOLUME parameters
type BASS_FX_VOLUME_PARAM struct {
	fTarget float32
	fCurrent float32
	fTime float32
	lCurve uint32
}

// DX8 effect parameter structures would go here (chorus, compressor, distortion, etc.)
// For brevity, adding just the essential ones

// BASS_CONFIG options
const (
	BASS_CONFIG_BUFFER             = 0
	BASS_CONFIG_UPDATEPERIOD       = 1
	BASS_CONFIG_GVOL_SAMPLE        = 4
	BASS_CONFIG_GVOL_STREAM        = 5
	BASS_CONFIG_GVOL_MUSIC         = 6
	BASS_CONFIG_CURVE_VOL          = 7
	BASS_CONFIG_CURVE_PAN          = 8
	BASS_CONFIG_FLOATDSP           = 9
	BASS_CONFIG_3DALGORITHM        = 10
	BASS_CONFIG_NET_TIMEOUT        = 11
	BASS_CONFIG_NET_BUFFER         = 12
	BASS_CONFIG_PAUSE_NOPLAY       = 13
	BASS_CONFIG_NET_PREBUF         = 15
	BASS_CONFIG_NET_PASSIVE        = 18
	BASS_CONFIG_REC_BUFFER         = 19
	BASS_CONFIG_NET_PLAYLIST       = 21
	BASS_CONFIG_MUSIC_VIRTUAL      = 22
	BASS_CONFIG_VERIFY             = 23
	BASS_CONFIG_UPDATETHREADS      = 24
	BASS_CONFIG_DEV_BUFFER         = 27
	BASS_CONFIG_REC_LOOPBACK       = 28
	BASS_CONFIG_VISTA_TRUEPOS      = 30
	BASS_CONFIG_IOS_SESSION        = 34
	BASS_CONFIG_IOS_MIXAUDIO       = 34
	BASS_CONFIG_DEV_DEFAULT        = 36
	BASS_CONFIG_NET_READTIMEOUT    = 37
	BASS_CONFIG_VISTA_SPEAKERS     = 38
	BASS_CONFIG_IOS_SPEAKER        = 39
	BASS_CONFIG_MF_DISABLE         = 40
	BASS_CONFIG_HANDLES            = 41
	BASS_CONFIG_UNICODE            = 42
	BASS_CONFIG_SRC                = 43
	BASS_CONFIG_SRC_SAMPLE         = 44
	BASS_CONFIG_ASYNCFILE_BUFFER   = 45
	BASS_CONFIG_OGG_PRESCAN        = 47
	BASS_CONFIG_MF_VIDEO           = 48
	BASS_CONFIG_AIRPLAY            = 49
	BASS_CONFIG_DEV_NONSTOP        = 50
	BASS_CONFIG_IOS_NOCATEGORY     = 51
	BASS_CONFIG_VERIFY_NET         = 52
	BASS_CONFIG_DEV_PERIOD         = 53
	BASS_CONFIG_FLOAT              = 54
	BASS_CONFIG_NET_SEEK           = 56
	BASS_CONFIG_AM_DISABLE         = 58
	BASS_CONFIG_NET_PLAYLIST_DEPTH = 59
	BASS_CONFIG_NET_PREBUF_WAIT    = 60
	BASS_CONFIG_ANDROID_SESSIONID  = 62
	BASS_CONFIG_WASAPI_PERSIST     = 65
	BASS_CONFIG_REC_WASAPI         = 66
	BASS_CONFIG_ANDROID_AAUDIO     = 67
	BASS_CONFIG_SAMPLE_ONEHANDLE   = 69
	BASS_CONFIG_DEV_TIMEOUT        = 70
	BASS_CONFIG_NET_META           = 71
	BASS_CONFIG_NET_RESTRATE       = 72
	BASS_CONFIG_REC_DEFAULT        = 73
	BASS_CONFIG_NORAMP             = 74
)

// Channel type constants
const (
	BASS_CTYPE_SAMPLE              = 1
	BASS_CTYPE_RECORD              = 2
	BASS_CTYPE_STREAM              = 0x10000
	BASS_CTYPE_STREAM_VORBIS       = 0x10002
	BASS_CTYPE_STREAM_OGG          = 0x10002
	BASS_CTYPE_STREAM_MP1          = 0x10003
	BASS_CTYPE_STREAM_MP2          = 0x10004
	BASS_CTYPE_STREAM_MP3          = 0x10005
	BASS_CTYPE_STREAM_AIFF         = 0x10006
	BASS_CTYPE_STREAM_CA           = 0x10007
	BASS_CTYPE_STREAM_MF           = 0x10008
	BASS_CTYPE_STREAM_AM           = 0x10009
	BASS_CTYPE_STREAM_SAMPLE       = 0x1000a
	BASS_CTYPE_STREAM_DUMMY        = 0x18000
	BASS_CTYPE_STREAM_DEVICE       = 0x18001
	BASS_CTYPE_STREAM_WAV          = 0x40000 // WAVE flag (LOWORD)
	BASS_CTYPE_STREAM_WAV_PCM      = 0x50001
	BASS_CTYPE_STREAM_WAV_FLOAT    = 0x50003
	BASS_CTYPE_MUSIC_MOD           = 0x20000
	BASS_CTYPE_MUSIC_MTM           = 0x20001
	BASS_CTYPE_MUSIC_S3M           = 0x20002
	BASS_CTYPE_MUSIC_XM            = 0x20003
	BASS_CTYPE_MUSIC_IT            = 0x20004
	BASS_CTYPE_MUSIC_MO3           = 0x00100
)
