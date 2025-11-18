package gobass

import "fmt"

// BASS error codes
const (
	BASS_OK                = 0   // All is OK
	BASS_ERROR_MEM         = 1   // Memory error
	BASS_ERROR_FILEOPEN    = 2   // Can't open the file
	BASS_ERROR_DRIVER      = 3   // Can't find a free/valid driver
	BASS_ERROR_BUFLOST     = 4   // The sample buffer was lost
	BASS_ERROR_HANDLE      = 5   // Invalid handle
	BASS_ERROR_FORMAT      = 6   // Unsupported sample format
	BASS_ERROR_POSITION    = 7   // Invalid position
	BASS_ERROR_INIT        = 8   // BASS_Init has not been successfully called
	BASS_ERROR_START       = 9   // BASS_Start has not been successfully called
	BASS_ERROR_SSL         = 10  // SSL/HTTPS support isn't available
	BASS_ERROR_REINIT      = 11  // Device needs to be reinitialized
	BASS_ERROR_ALREADY     = 14  // Already initialized/paused/whatever
	BASS_ERROR_NOTAUDIO    = 17  // File does not contain audio
	BASS_ERROR_NOCHAN      = 18  // Can't get a free channel
	BASS_ERROR_ILLTYPE     = 19  // An illegal type was specified
	BASS_ERROR_ILLPARAM    = 20  // An illegal parameter was specified
	BASS_ERROR_NO3D        = 21  // No 3D support
	BASS_ERROR_NOEAX       = 22  // No EAX support
	BASS_ERROR_DEVICE      = 23  // Illegal device number
	BASS_ERROR_NOPLAY      = 24  // Not playing
	BASS_ERROR_FREQ        = 25  // Illegal sample rate
	BASS_ERROR_NOTFILE     = 27  // The stream is not a file stream
	BASS_ERROR_NOHW        = 29  // No hardware voices available
	BASS_ERROR_EMPTY       = 31  // The file has no sample data
	BASS_ERROR_NONET       = 32  // No internet connection could be opened
	BASS_ERROR_CREATE      = 33  // Couldn't create the file
	BASS_ERROR_NOFX        = 34  // Effects are not available
	BASS_ERROR_NOTAVAIL    = 37  // Requested data/action is not available
	BASS_ERROR_DECODE      = 38  // The channel is/isn't a "decoding channel"
	BASS_ERROR_DX          = 39  // A sufficient DirectX version is not installed
	BASS_ERROR_TIMEOUT     = 40  // Connection timedout
	BASS_ERROR_FILEFORM    = 41  // Unsupported file format
	BASS_ERROR_SPEAKER     = 42  // Unavailable speaker
	BASS_ERROR_VERSION     = 43  // Invalid BASS version (used by add-ons)
	BASS_ERROR_CODEC       = 44  // Codec is not available/supported
	BASS_ERROR_ENDED       = 45  // The channel/file has ended
	BASS_ERROR_BUSY        = 46  // The device is busy
	BASS_ERROR_UNSTREAMABLE = 47 // Unstreamable file
	BASS_ERROR_PROTOCOL    = 48  // Unsupported protocol
	BASS_ERROR_DENIED      = 49  // Access denied
	BASS_ERROR_FREEING     = 50  // Being freed
	BASS_ERROR_CANCEL      = 51  // Cancelled
	BASS_ERROR_UNKNOWN     = -1  // Some other mystery problem
)

// BASSError represents a BASS error with code and description
type BASSError struct {
	Code        int
	Description string
}

// Error implements the error interface
func (e *BASSError) Error() string {
	return fmt.Sprintf("BASS error %d: %s", e.Code, e.Description)
}

// errorDescriptions maps error codes to their descriptions
var errorDescriptions = map[int]string{
	BASS_OK:                "All is OK",
	BASS_ERROR_MEM:         "Memory error",
	BASS_ERROR_FILEOPEN:    "Can't open the file",
	BASS_ERROR_DRIVER:      "Can't find a free/valid driver",
	BASS_ERROR_BUFLOST:     "The sample buffer was lost",
	BASS_ERROR_HANDLE:      "Invalid handle",
	BASS_ERROR_FORMAT:      "Unsupported sample format",
	BASS_ERROR_POSITION:    "Invalid position",
	BASS_ERROR_INIT:        "BASS_Init has not been successfully called",
	BASS_ERROR_START:       "BASS_Start has not been successfully called",
	BASS_ERROR_SSL:         "SSL/HTTPS support isn't available",
	BASS_ERROR_REINIT:      "Device needs to be reinitialized",
	BASS_ERROR_ALREADY:     "Already initialized/paused/whatever",
	BASS_ERROR_NOTAUDIO:    "File does not contain audio",
	BASS_ERROR_NOCHAN:      "Can't get a free channel",
	BASS_ERROR_ILLTYPE:     "An illegal type was specified",
	BASS_ERROR_ILLPARAM:    "An illegal parameter was specified",
	BASS_ERROR_NO3D:        "No 3D support",
	BASS_ERROR_NOEAX:       "No EAX support",
	BASS_ERROR_DEVICE:      "Illegal device number",
	BASS_ERROR_NOPLAY:      "Not playing",
	BASS_ERROR_FREQ:        "Illegal sample rate",
	BASS_ERROR_NOTFILE:     "The stream is not a file stream",
	BASS_ERROR_NOHW:        "No hardware voices available",
	BASS_ERROR_EMPTY:       "The file has no sample data",
	BASS_ERROR_NONET:       "No internet connection could be opened",
	BASS_ERROR_CREATE:      "Couldn't create the file",
	BASS_ERROR_NOFX:        "Effects are not available",
	BASS_ERROR_NOTAVAIL:    "Requested data/action is not available",
	BASS_ERROR_DECODE:      "The channel is/isn't a \"decoding channel\"",
	BASS_ERROR_DX:          "A sufficient DirectX version is not installed",
	BASS_ERROR_TIMEOUT:     "Connection timedout",
	BASS_ERROR_FILEFORM:    "Unsupported file format",
	BASS_ERROR_SPEAKER:     "Unavailable speaker",
	BASS_ERROR_VERSION:     "Invalid BASS version (used by add-ons)",
	BASS_ERROR_CODEC:       "Codec is not available/supported",
	BASS_ERROR_ENDED:       "The channel/file has ended",
	BASS_ERROR_BUSY:        "The device is busy",
	BASS_ERROR_UNSTREAMABLE: "Unstreamable file",
	BASS_ERROR_PROTOCOL:    "Unsupported protocol",
	BASS_ERROR_DENIED:      "Access denied",
	BASS_ERROR_FREEING:     "Being freed",
	BASS_ERROR_CANCEL:      "Cancelled",
	BASS_ERROR_UNKNOWN:     "Some other mystery problem",
}

// getBASSError calls BASS_ErrorGetCode and returns a BASSError
func getBASSError() error {
	code := BASS_ErrorGetCode()
	if code == BASS_OK {
		return nil
	}

	description, ok := errorDescriptions[int(code)]
	if !ok {
		description = "Unknown error"
	}

	return &BASSError{
		Code:        int(code),
		Description: description,
	}
}

// newBASSError creates a BASSError from a code
func newBASSError(code int) error {
	if code == BASS_OK {
		return nil
	}

	description, ok := errorDescriptions[code]
	if !ok {
		description = "Unknown error"
	}

	return &BASSError{
		Code:        code,
		Description: description,
	}
}
