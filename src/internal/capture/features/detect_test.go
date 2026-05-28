package features_test

import (
	"testing"

	"github.com/repasscloud/inventory/internal/capture/features"
	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fullFeaturesJSON contains: webcam, IR camera, fingerprint, touchscreen, smart card.
const fullFeaturesJSON = `[
  {
    "Name": "Integrated Camera",
    "Description": "Integrated Camera",
    "DeviceID": "USB\\VID_04F2&PID_B627\\200901010001",
    "ClassGuid": "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}",
    "Status": "OK"
  },
  {
    "Name": "IR Camera",
    "Description": "IR Camera",
    "DeviceID": "USB\\VID_04F2&PID_B64F\\200901010002",
    "ClassGuid": "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}",
    "Status": "OK"
  },
  {
    "Name": "Synaptics WBDI Fingerprint Reader",
    "Description": "Synaptics WBDI",
    "DeviceID": "USB\\VID_06CB&PID_00A2\\ABC123",
    "ClassGuid": "{53d29ef7-377c-4d14-864b-eb3a85769359}",
    "Status": "OK"
  },
  {
    "Name": "HID-compliant touch screen",
    "Description": "HID-compliant touch screen",
    "DeviceID": "HID\\VID_04F3&PID_2D4A&TOUCHSCREEN\\4&ABC",
    "ClassGuid": "{745a17a0-74d3-11d0-b6fe-00a0c90f57da}",
    "Status": "OK"
  },
  {
    "Name": "Smart Card Reader",
    "Description": "LNVNB161216-Smart Card Reader",
    "DeviceID": "USB\\VID_0BDA&PID_0165\\SMARTCARD",
    "ClassGuid": "{50dd5230-ba8a-11d1-bf5d-0000f805f530}",
    "Status": "OK"
  }
]`

// webcamOnlyJSON contains just a single webcam device.
const webcamOnlyJSON = `[
  {
    "Name": "Integrated Camera",
    "Description": "Integrated Camera",
    "DeviceID": "USB\\VID_04F2&PID_B627\\001",
    "ClassGuid": "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}",
    "Status": "OK"
  }
]`

// fingerprintOnlyJSON contains a biometric fingerprint device.
const fingerprintOnlyJSON = `[
  {
    "Name": "ELAN WBF Fingerprint Sensor",
    "Description": "ELAN WBF Fingerprint Sensor",
    "DeviceID": "USB\\VID_04F3&PID_0903\\ABC",
    "ClassGuid": "{53d29ef7-377c-4d14-864b-eb3a85769359}",
    "Status": "OK"
  }
]`

// irDistinctJSON contains both an IR camera and a regular webcam.
const irDistinctJSON = `[
  {
    "Name": "Windows Hello Face Camera",
    "Description": "Windows Hello Face Camera",
    "DeviceID": "USB\\VID_04F2&PID_B64F\\001",
    "ClassGuid": "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}",
    "Status": "OK"
  },
  {
    "Name": "Integrated Camera",
    "Description": "Integrated Camera",
    "DeviceID": "USB\\VID_04F2&PID_B627\\002",
    "ClassGuid": "{ca3e7ab9-b4c3-4ae6-8251-579ef933890f}",
    "Status": "OK"
  }
]`

// emptyFeaturesJSON simulates a machine with no features.
const emptyFeaturesJSON = `[]`

func TestDetect_AllFeaturesPresent(t *testing.T) {
	runner := powershell.NewMockRunner()
	// The broad pnp script contains "Win32_PnPEntity".
	runner.AddResponse("Win32_PnPEntity", fullFeaturesJSON)
	// Smart card script.
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	// Lenovo backlight script — not found.
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "NOT_FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)
	require.NotNil(t, f)

	assert.True(t, f.Webcam.Detected, "webcam should be detected")
	assert.Equal(t, "Integrated Camera", f.Webcam.Name)

	assert.True(t, f.IRCamera.Detected, "IR camera should be detected")
	assert.Equal(t, "IR Camera", f.IRCamera.Name)

	assert.True(t, f.FingerprintReader.Detected, "fingerprint reader should be detected")

	assert.True(t, f.Touchscreen.Detected, "touchscreen should be detected")

	assert.True(t, f.SmartCardReader.Detected, "smart card reader should be detected")
}

func TestDetect_WebcamOnly(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", webcamOnlyJSON)
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "NOT_FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)

	assert.True(t, f.Webcam.Detected)
	assert.False(t, f.IRCamera.Detected)
	assert.False(t, f.FingerprintReader.Detected)
	assert.False(t, f.Touchscreen.Detected)
}

func TestDetect_FingerprintDetected(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", fingerprintOnlyJSON)
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "NOT_FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)

	assert.True(t, f.FingerprintReader.Detected)
	assert.Equal(t, "ELAN WBF Fingerprint Sensor", f.FingerprintReader.Name)
	assert.False(t, f.Webcam.Detected)
}

func TestDetect_IRCameraDistinctFromWebcam(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", irDistinctJSON)
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "NOT_FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)

	// IR camera detected separately from webcam.
	assert.True(t, f.IRCamera.Detected, "Windows Hello Face Camera should be IR camera")
	assert.True(t, f.Webcam.Detected, "Integrated Camera should be webcam")
	// Names should differ.
	assert.NotEqual(t, f.IRCamera.Name, f.Webcam.Name)
}

func TestDetect_LenovoBacklightDetected(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", emptyFeaturesJSON)
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	// Simulate Lenovo WMI backlight found.
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)
	assert.True(t, f.BacklitKeyboard.Detected, "Lenovo WMI backlight check should detect it")
}

func TestDetect_NoFeatures(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)
	assert.False(t, f.Webcam.Detected)
	assert.False(t, f.IRCamera.Detected)
	assert.False(t, f.FingerprintReader.Detected)
	assert.False(t, f.Touchscreen.Detected)
	assert.False(t, f.SmartCardReader.Detected)
	assert.False(t, f.NFC.Detected)
}

func TestToFeaturesInfo_MapsCorrectly(t *testing.T) {
	runner := powershell.NewMockRunner()
	runner.AddResponse("Win32_PnPEntity", fullFeaturesJSON)
	runner.AddResponse("Win32_SmartCardReader", `[]`)
	runner.AddResponse("LENOVO_KEYBOARD_LIGHT", "NOT_FOUND")
	runner.SetDefault("[]")

	f, err := features.Detect(runner)
	require.NoError(t, err)

	info := features.ToFeaturesInfo(f)
	assert.Equal(t, f.FingerprintReader.Detected, info.FingerprintReader)
	assert.Equal(t, f.NFC.Detected, info.NFCReader)
	assert.Equal(t, f.SmartCardReader.Detected, info.SmartCardReader)
	assert.Equal(t, f.Webcam, info.Webcam)
	assert.Equal(t, f.IRCamera, info.IRCamera)
}
