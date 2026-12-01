package m3u8

/*
Playlist generation tests.
*/

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/matryer/is"
)

// Check how master and media playlists implement common Playlist interface
func TestInterfaceImplemented(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	CheckType(t, m)
	p, e := NewMediaPlaylist(1, 2)
	is.NoErr(e) // create media playlist must be successful
	CheckType(t, p)
}

// Create new media playlist with wrong size (must be failed)
func TestCreateMediaPlaylistWithWrongSize(t *testing.T) {
	is := is.New(t)
	_, e := NewMediaPlaylist(2, 1) // wrong winsize
	is.True(e != nil)              // create media playlist with wrong winsize  must fail
}

// Tests the last method on media playlist
func TestLastSegmentMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(5, 5)
	is.Equal(p.last(), uint(4)) // last segment of empty playlist must be 4
	for i := uint(0); i < 5; i++ {
		_ = p.Append("uri.ts", 4, "")
		is.Equal(p.last(), i) // last segment must be equal to i
	}
}

// Create new media playlist
// Add two segments to media playlist
func TestAddSegmentToMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(1, 2)
	is.NoErr(e) // Create media playlist should be successful
	e = p.Append("test01.ts", 10.0, "title")
	is.NoErr(e)                              // Add 1st segment to a media playlist should be successful
	is.Equal(p.Segments[0].URI, "test01.ts") // Check URI of the 1st segment
	is.Equal(p.Segments[0].Duration, 10.0)   // Check duration of the 1st segment
	is.Equal(p.Segments[0].Title, "title")   // Check title of the 1st segment
	is.Equal(p.Segments[0].SeqId, uint64(0)) // Check SeqId of the 1st segment
}

func TestAppendSegmentToMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(2, 2)
	e := p.AppendSegment(&MediaSegment{Duration: 10})
	is.NoErr(e)                          // Add 1st segment to a media playlist should be successful
	is.Equal(p.TargetDuration, uint(10)) // target duration should be set to 10
	e = p.AppendSegment(&MediaSegment{Duration: 10})
	is.NoErr(e) // Add 2nd segment to a media playlist should be successful
	e = p.AppendSegment(&MediaSegment{Duration: 10})
	is.True(e != nil)            // Add 3rd segment to a media playlist should fail
	is.Equal(p.Count(), uint(2)) // Count of segments should be 2, the capacity of the playlist
	if p.SeqNo != 0 || p.Segments[0].SeqId != 0 || p.Segments[1].SeqId != 1 {
		t.Errorf("Excepted SeqNo and SeqId: 0/0/1, got: %v/%v/%v", p.SeqNo, p.Segments[0].SeqId, p.Segments[1].SeqId)
	}
}

// Create new media playlist
// Add three segments to media playlist
// Set discontinuity tag for the 2nd segment.
func TestDiscontinuityForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 4)
	is.NoErr(e) // Create media playlist should be successful
	p.Close()
	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment to a media playlist should be successful
	e = p.Append("test02.ts", 6.0, "")
	is.NoErr(e) // Add 2nd segment to a media playlist should be successful
	e = p.SetDiscontinuity()
	is.NoErr(e) // Set discontinuity tag should be successful
	e = p.Append("test03.ts", 6.0, "")
	is.NoErr(e) // Add 3nd segment to a media playlist should be successful
	// fmt.Println(p.Encode().String())
}

// Create new media playlist
// Add three segments to media playlist
// Set program date and time for 2nd segment.
// Set discontinuity tag for the 2nd segment.
func TestProgramDateTimeForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 4)
	is.NoErr(e) // Create media playlist should be successful
	p.Close()
	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment to a media playlist should be successful
	e = p.Append("test02.ts", 6.0, "")
	is.NoErr(e) // Add 2nd segment to a media playlist should be successful
	loc, _ := time.LoadLocation("Europe/Moscow")
	e = p.SetProgramDateTime(time.Date(2010, time.November, 30, 16, 25, 0, 125*1e6, loc))
	is.NoErr(e) // setProgramDateTime should be successful
	e = p.SetDiscontinuity()
	is.NoErr(e) // Set discontinuity tag should be successful
	e = p.Append("test03.ts", 6.0, "")
	is.NoErr(e) // Add 3nd segment to a media playlist should be successful
	// fmt.Println(p.Encode().String())
}

// Create new media playlist with capacity 10 elements
// Try to add 11 segments to media playlist (oversize error)
func TestOverAddSegmentsToMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(1, 10)
	is.NoErr(e) // Create media playlist with capacity 10 should be successful
	for i := 0; i < 10; i++ {
		e = p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add first 10 segments should be successful
	}
	e = p.Append(fmt.Sprintf("test%d.ts", 10), 5.0, "")
	is.True(e != nil) // Add 11th segment should fail
}

func TestSetSCTE35(t *testing.T) {
	p, _ := NewMediaPlaylist(1, 2)
	scte := &SCTE{Cue: "some cue"}
	if err := p.SetSCTE35(scte); err == nil {
		t.Error("SetSCTE35 expected empty playlist error")
	}
	_ = p.Append("test01.ts", 10.0, "title")
	if err := p.SetSCTE35(scte); err != nil {
		t.Errorf("SetSCTE35 did not expect error: %v", err)
	}
	if !reflect.DeepEqual(p.Segments[0].SCTE, scte) {
		t.Errorf("SetSCTE35\nexp: %#v\ngot: %#v", scte, p.Segments[0].SCTE)
	}
}

// TestSetSCTE35CueIn: a segment carrying both a CUE-IN and a CUE-OUT
// (back-to-back breaks) writes the CUE-IN first, closing the previous break
// before the next one opens.
func TestSetSCTE35CueIn(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(3, 3)
	is.NoErr(err)

	if err := p.SetSCTE35CueIn(); err == nil {
		t.Error("SetSCTE35CueIn expected empty playlist error")
	}

	// A 6s ad immediately chained to a 12s ad: the second break starts on
	// the exact frame (and segment boundary) where the first one ends. Each
	// cue carries the splice_insert of its own break.
	cue6 := "/DAlAAAAAAAAAP/wFAUAAAABf+/+AA27oP4ACD1gAAAAAAAA65jKxw=="
	cue12 := "/DAlAAAAAAAAAP/wFAUAAAACf+/+ABX5AP4AEHrAAAAAAAAA641gBQ=="
	is.NoErr(p.Append("media0.ts", 6.0, ""))
	is.NoErr(p.SetSCTE35(&SCTE{Syntax: SCTE35_OATCLS, CueType: SCTE35Cue_Start, Cue: cue6, Time: 6}))
	is.NoErr(p.Append("media1.ts", 6.0, ""))
	is.NoErr(p.SetSCTE35CueIn())
	is.NoErr(p.SetSCTE35(&SCTE{Syntax: SCTE35_OATCLS, CueType: SCTE35Cue_Start, Cue: cue12, Time: 12}))
	is.NoErr(p.Append("media2.ts", 6.0, ""))

	out := p.Encode().String()
	cueIn := strings.Index(out, "#EXT-X-CUE-IN")
	secondOut := strings.Index(out, "#EXT-X-CUE-OUT:12")
	if cueIn < 0 {
		t.Fatal("CUE-IN missing from output")
	}
	if secondOut < 0 {
		t.Fatal("second CUE-OUT missing from output")
	}
	if cueIn > secondOut {
		t.Errorf("CUE-IN written after the CUE-OUT it should precede:\n%s", out)
	}

	// Marking a segment after an encode must invalidate the cache.
	p2, err := NewMediaPlaylist(2, 2)
	is.NoErr(err)
	is.NoErr(p2.Append("media0.ts", 6.0, ""))
	_ = p2.Encode() // fill the cache
	is.NoErr(p2.SetSCTE35CueIn())
	if !strings.Contains(p2.Encode().String(), "#EXT-X-CUE-IN") {
		t.Error("SetSCTE35CueIn after Encode: stale cache served without the CUE-IN")
	}
}

func TestAppendTrailingDateRange(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(0, 5)
	is.NoErr(err)
	is.NoErr(p.Append("video1.mp4", 5.76, ""))
	_ = p.Encode() // fill the cache
	plannedDur := 30.0
	p.AppendTrailingDateRange(&DateRange{
		ID:              "80",
		StartDate:       time.Date(2024, 11, 25, 14, 57, 19, 0, time.UTC),
		PlannedDuration: &plannedDur,
		SCTE35Out:       "0xFC00",
	})
	is.Equal(p.SCTE35Syntax(), SCTE35_DATERANGE)
	encoded := p.Encode().String()
	is.True(strings.Contains(encoded, `#EXT-X-DATERANGE:ID="80"`)) // cache reset and trailing tag written
}

// Create new media playlist
// Don't add segments
// Expect error when trying to set EXT-X-GAP
func TestGap(t *testing.T) {
	p, _ := NewMediaPlaylist(1, 2)
	if err := p.SetGap(); err == nil {
		t.Error("SetGap expected empty playlist error")
	}
	_ = p.Append("test01.ts", 10.0, "title")
	if err := p.SetGap(); err != nil {
		t.Errorf("SetGap did not expect error: %v", err)
	}
	if !p.Segments[0].Gap {
		t.Error("SetGap did not set gap")
	}
}

func TestKeysAndDiscontinuity(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(0, 10)
	is.NoErr(err)
	err = p.Append("test01.ts", 5.0, "")
	is.NoErr(err)
	err = p.SetKey("AES-128", "https://example.com", "iv", "", "")
	is.NoErr(err)
	err = p.Append("test02.ts", 5.0, "")
	is.NoErr(err)
	err = p.SetDiscontinuity()
	is.NoErr(err)
	err = p.SetKey("AES-128", "https://example.com", "iv", "", "")
	is.NoErr(err)
	expected := `#EXT-X-KEY:METHOD=AES-128,URI="https://example.com",IV=iv
#EXTINF:5.000,
test01.ts
#EXT-X-DISCONTINUITY
#EXT-X-KEY:METHOD=AES-128,URI="https://example.com",IV=iv
#EXTINF:5.000,
test02.ts`
	is.True(strings.Contains(p.String(), expected)) // Key is not included in the playlist
}

// Create new media playlist
// Add segment to media playlist
// Set SCTE
func TestSetSCTEForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		Cue      string
		ID       string
		Time     float64
		Expected string
	}{
		{"CueData1", "", 0, `#EXT-SCTE35:CUE="CueData1"` + "\n"},
		{"CueData2", "ID2", 0, `#EXT-SCTE35:CUE="CueData2",ID="ID2"` + "\n"},
		{"CueData3", "ID3", 3.141, `#EXT-SCTE35:CUE="CueData3",ID="ID3",TIME=3.141` + "\n"},
		{"CueData4", "", 3.1, `#EXT-SCTE35:CUE="CueData4",TIME=3.1` + "\n"},
		{"CueData5", "", 3.0, `#EXT-SCTE35:CUE="CueData5",TIME=3` + "\n"},
	}

	for _, test := range tests {
		t.Run(test.Cue, func(t *testing.T) {
			p, e := NewMediaPlaylist(1, 1)
			p.SetWritePrecision(-1) // As many decimals as needed
			is.NoErr(e)             // Create media playlist should be successful
			e = p.Append("test01.ts", 5.0, "")
			is.NoErr(e) //  Add 1st segment to a media playlist should be successful
			e = p.SetSCTE(test.Cue, test.ID, test.Time)
			is.NoErr(e)                                          // Set SCTE to a media playlist should be successful
			is.True(strings.Contains(p.String(), test.Expected)) // Check SCTE in a media playlist
		})
	}
}

// Create new media playlist
// Add segment to media playlist
// Set encryption key
func TestSetKeyForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		KeyFormat         string
		KeyFormatVersions string
		ExpectVersion     uint8
	}{
		{"", "", 3},
		{"Format", "", 5},
		{"", "Version", 5},
		{"Format", "Version", 5},
	}

	for _, test := range tests {
		p, e := NewMediaPlaylist(3, 5)
		is.NoErr(e) // Create media playlist should be successful
		e = p.Append("test01.ts", 5.0, "")
		is.NoErr(e) // Add 1st segment to a media playlist should be successful
		e = p.SetKey("AES-128", "https://example.com", "iv", test.KeyFormat, test.KeyFormatVersions)
		is.NoErr(e)                         // Set key to a media playlist should be successful
		is.Equal(p.ver, test.ExpectVersion) // Check key playlist version
	}
}

// Create new media playlist
// Add segment to media playlist
// Set encryption key
func TestSetDefaultKeyForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		KeyFormat         string
		KeyFormatVersions string
		ExpectVersion     uint8
	}{
		{"", "", 3},
		{"Format", "", 5},
		{"", "Version", 5},
		{"Format", "Version", 5},
	}

	for _, test := range tests {
		p, e := NewMediaPlaylist(3, 5)
		is.NoErr(e) // Create media playlist should be successful
		e = p.SetDefaultKey("AES-128", "https://example.com", "iv", test.KeyFormat,
			test.KeyFormatVersions)
		is.NoErr(e)                         // Set key to a media playlist should be successful
		is.Equal(p.ver, test.ExpectVersion) // Check key playlist version
	}
}

// Create new media playlist
// Set default map with byte range
func TestSetDefaultMapForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	p.SetDefaultMap("https://example.com", 1000*1024, 1024*1024)

	expected := `EXT-X-MAP:URI="https://example.com",BYTERANGE="1024000@1048576"`
	is.True(strings.Contains(p.String(), expected)) // map is not included in the playlist
}

// Create new media playlist
// Set amount of skipped segments
func TestSetSkippedForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	p.SetSkipped(2)
	expected := `#EXT-X-SKIP:SKIPPED-SEGMENTS=2`
	is.True(strings.Contains(p.String(), expected))
}

// Create new media playlist
// Add segment to media playlist
// Set map on segment
func TestSetMapForMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment to a media playlist should be successful
	e = p.SetMap("https://example.com", 1000*1024, 1024*1024)
	is.NoErr(e) // Set map to a media playlist should be successful

	expected := `EXT-X-MAP:URI="https://example.com",BYTERANGE="1024000@1048576"
#EXTINF:5.000,
test01.ts`
	is.True(strings.Contains(p.String(), expected)) // map is included in the playlist with segment
}

// Create new media playlist
// Set default map
// Add segment to media playlist with two different maps.
// Only the second should be included in the playlist.
func TestEncodeMediaPlaylistWithDefaultMap(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(3, 5)
	is.NoErr(err) // Create media playlist should be successful
	p.SetDefaultMap("https://example.com", 1000*1024, 1024*1024)

	err = p.Append("test01.ts", 5.0, "")
	is.NoErr(err) // Add 1st segment to a media playlist should be successful
	err = p.SetMap("https://example.com", 1000*1024, 1024*1024)
	is.NoErr(err) // Set map to a media playlist should be successful, but not set since same as default.

	err = p.Append("test02.ts", 5.0, "")
	is.NoErr(err) // Add 1st segment to a media playlist should be successful
	err = p.SetMap("https://example2.com", 1000*1024, 1024*1024)
	is.NoErr(err) // Set map to a media playlist should be successful, but not set since same as already set.

	err = p.SetDiscontinuity()
	is.NoErr(err) // Set discontinuity tag should be successful

	err = p.Append("test03.ts", 5.0, "")
	is.NoErr(err) // Add 1st segment to a media playlist should be successful
	err = p.SetMap("https://example2.com", 1000*1024, 1024*1024)
	is.NoErr(err) // Set map to a media playlist should be successful, but not set since same as already set.

	encoded := p.String()
	expected := `EXT-X-MAP:URI="https://example.com",BYTERANGE="1024000@1048576"`
	is.Equal(1, strings.Count(encoded, expected)) // default map is included in the playlist just once

	expected = `EXT-X-MAP:URI="https://example2.com",BYTERANGE="1024000@1048576"`
	is.Equal(1, strings.Count(encoded, expected)) // new map is included in the playlist just once

	split := strings.Split(encoded, "#EXT-X-DISCONTINUITY")
	is.Equal(2, len(split)) // discontinuity tag is included one time

	expected = `EXT-X-MAP:URI="https://example2.com",BYTERANGE="1024000@1048576"`
	is.Equal(1, strings.Count(split[1], expected)) // new map should be after discontinuity tag
}

// Create new media playlist
// Add custom playlist tag
// Add segment with custom tag
func TestEncodeMediaPlaylistWithCustomTags(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(1, 1)
	is.NoErr(e) // Create media playlist should be successful

	customPTag := &MockCustomTag{
		name:          "#CustomPTag",
		encodedString: "#CustomPTag",
	}
	p.SetCustomTag(customPTag)

	customEmptyPTag := &MockCustomTag{
		name:          "#CustomEmptyPTag",
		encodedString: "",
	}
	p.SetCustomTag(customEmptyPTag)

	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment should be successful

	customSTag := &MockCustomTag{
		name:          "#CustomSTag",
		encodedString: "#CustomSTag",
	}
	e = p.SetCustomSegmentTag(customSTag)
	is.NoErr(e) // Set CustomTag to segment should be successful

	customEmptySTag := &MockCustomTag{
		name:          "#CustomEmptySTag",
		encodedString: "",
	}
	e = p.SetCustomSegmentTag(customEmptySTag)
	is.NoErr(e) // Set CustomTag to segment should be successful

	encoded := p.String()
	expectedStrings := []string{"#CustomPTag", "#CustomSTag"}
	for _, expected := range expectedStrings {
		is.True(strings.Contains(encoded, expected)) // custom tags should be included in the playlist
	}
	unexpectedStrings := []string{"#CustomEmptyPTag", "#CustomEmptySTag"}
	for _, unexpected := range unexpectedStrings {
		is.True(!strings.Contains(encoded, unexpected)) // empty custom tags should not be included in the playlist
	}
}

// Create new media playlist
// Add two segments to media playlist
// Encode structures to HLS
func TestEncodeMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment to a media playlist should be successful
	expected := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:5
#EXTINF:5.000,
test01.ts
`
	out := p.String()
	is.Equal(out, expected) // Encode media playlist does not match expected
}

func TestMediaPlaylistMutationsInvalidateCache(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(3, 5)
	is.NoErr(err)
	is.NoErr(p.Append("segment0.ts", 4, ""))

	_ = p.Encode() // fill the cache; each assertion below refills it before the next mutation
	is.NoErr(p.AppendPartial("segment1.0.ts", 1, true))
	is.True(strings.Contains(p.Encode().String(), `URI="segment1.0.ts"`))

	p.SetPreloadHint("PART", "segment1.1.ts")
	is.True(strings.Contains(p.Encode().String(), `#EXT-X-PRELOAD-HINT:TYPE=PART,URI="segment1.1.ts"`))

	is.NoErr(p.SetServerControl(&ServerControl{PartHoldBack: 3, CanBlockReload: true}))
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-SERVER-CONTROL:"))

	is.NoErr(p.SetGap())
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-GAP\n"))

	p.SetVersion(9)
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-VERSION:9\n"))

	p.Close()
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-ENDLIST\n"))
	p.Close()
	is.Equal(strings.Count(p.Encode().String(), "#EXT-X-ENDLIST\n"), 1)
}

func TestMasterPlaylistMutationsInvalidateCache(t *testing.T) {
	is := is.New(t)
	p := NewMasterPlaylist()

	_ = p.Encode() // fill the cache; each assertion below refills it before the next mutation
	p.SetIndependentSegments(true)
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-INDEPENDENT-SEGMENTS\n"))

	is.NoErr(p.AppendDefine(Define{Name: "token", Type: VALUE, Value: "value"}))
	is.True(strings.Contains(p.Encode().String(), `#EXT-X-DEFINE:NAME="token",VALUE="value"`))

	p.SetCustomTag(&MockCustomTag{name: "#EXT-X-CUSTOM:", encodedString: "#EXT-X-CUSTOM:value"})
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-CUSTOM:value\n"))

	p.SetVersion(8)
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-VERSION:8\n"))
}

// Encode must not change the playlist, so that repeated calls give the same
// result and appending after an Encode still yields the correct window.
func TestEncodeMediaPlaylistIdempotent(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 10)
	is.NoErr(e)
	for i := 0; i < 5; i++ {
		e = p.Append(fmt.Sprintf("seg%d.ts", i), 6.0, "")
		is.NoErr(e)
	}
	// winsize is 3, so only the last 3 of the 5 segments are in the window
	expected := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-MEDIA-SEQUENCE:2
#EXT-X-TARGETDURATION:6
#EXTINF:6.000,
seg2.ts
#EXTINF:6.000,
seg3.ts
#EXTINF:6.000,
seg4.ts
`
	head, count := p.head, p.count
	for i := 1; i <= 3; i++ {
		p.ResetCache()
		is.Equal(p.Encode().String(), expected) // every Encode must give the full window
		is.Equal(p.head, head)                  // Encode must not move the head pointer
		is.Equal(p.count, count)                // Encode must not change the segment count
		is.Equal(len(p.GetAllSegments()), 5)    // all appended segments must be retained
	}

	// appending after an Encode must slide the window by one, not corrupt it
	e = p.Append("seg5.ts", 6.0, "")
	is.NoErr(e)
	p.ResetCache()
	out := p.Encode().String()
	is.True(strings.Contains(out, "seg3.ts"))  // window must start at seg3
	is.True(strings.Contains(out, "seg5.ts"))  // window must end at the new segment
	is.True(!strings.Contains(out, "seg2.ts")) // seg2 must have left the window
}

// The segment slice is a ring buffer, so the output window may wrap past the end
// of the slice once more than capacity segments have been added.
func TestEncodeMediaPlaylistRingWraparound(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e)
	// slide well past capacity so that head and tail both wrap around
	for i := 0; i < 12; i++ {
		p.Slide(fmt.Sprintf("s%d.ts", i), 6.0, "")
		p.ResetCache()
		is.True(len(p.Encode().String()) > 0) // Encode must not panic on a wrapped window
	}
	expected := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-MEDIA-SEQUENCE:9
#EXT-X-TARGETDURATION:6
#EXTINF:6.000,
s9.ts
#EXTINF:6.000,
s10.ts
#EXTINF:6.000,
s11.ts
`
	p.ResetCache()
	is.Equal(p.Encode().String(), expected) // wrapped window must hold the last 3 segments
}

// EXT-X-MEDIA-SEQUENCE must be the sequence number of the first segment that the
// playlist describes, which is the first segment of the output window.
func TestEncodeMediaPlaylistMediaSequence(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(2, 10)
	is.NoErr(e)
	is.True(strings.Contains(p.String(), "#EXT-X-MEDIA-SEQUENCE:0")) // empty playlist uses SeqNo

	for i := 0; i < 4; i++ {
		e = p.Append(fmt.Sprintf("seg%d.ts", i), 6.0, "")
		is.NoErr(e)
		p.ResetCache()
		// with winsize 2 the window start trails the newest segment by one
		wantSeqNo := uint64(0)
		if i > 0 {
			wantSeqNo = uint64(i) - 1
		}
		expTag := fmt.Sprintf("#EXT-X-MEDIA-SEQUENCE:%d", wantSeqNo)
		is.True(strings.Contains(p.Encode().String(), expTag+"\n")) // must match window start
	}

	// Remove advances the head, and the window start with it
	is.NoErr(p.Remove())
	p.ResetCache()
	is.True(strings.Contains(p.Encode().String(), "#EXT-X-MEDIA-SEQUENCE:2\n"))
}

func TestEncodeMediaPlaylistWithGaps(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	p.SetVersion(8)
	e = p.Append("test01.ts", 5.0, "")
	is.NoErr(e) // Add 1st segment to a media playlist should be successful
	e = p.SetGap()
	is.NoErr(e) // Set gap tag should be successful
	expected := `#EXTM3U
#EXT-X-VERSION:8
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:5
#EXT-X-GAP
#EXTINF:5.000,
test01.ts
`
	out := p.String()
	is.Equal(out, expected) // Encode media playlist does not match expected
}

func TestEncodeLowLatencyMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(5, 10)
	is.NoErr(e)                  // Create media playlist should be successful
	p.PartTargetDuration = 1.002 // Set tag #EXT-X-PART-INF:PART-TARGET

	e = p.AppendPartial("test01.1.ts", 1.0, true)
	is.True(e != nil) // Add partial segments to an empty media playlist should fail

	e = p.Append("test00.m4s", 4.0, "")
	is.NoErr(e) // Add segment to a media playlist should be successful

	segments := [][]string{
		{"test01.1.m4s", "test01.2.m4s", "test01.3.m4s", "test01.4.m4s", "test01.m4s"},
		{"test02.1.m4s", "test02.2.m4s", "test02.3.m4s", "test02.4.m4s", "test02.m4s"},
		{"test03.1.m4s", "test03.2.m4s", "test03.3.m4s", "test03.4.m4s", "test03.m4s"},
		{"test04.1.m4s", "test04.2.m4s", "test04.3.m4s", "test04.4.m4s", "test04.m4s"},
		{"test05.1.m4s"}}
	for _, psList := range segments {
		for index, ps := range psList {
			if index > 0 && index == len(psList)-1 {
				e = p.Append(ps, 4.0, "")
				is.NoErr(e) // Add segment to a media playlist should be successful
			} else {
				e = p.AppendPartial(ps, 1.0, true)
				is.NoErr(e) // Add partial segment to a media playlist should be successful
			}
		}
	}

	is.Equal(p.TotalDuration(), 20.0) // Total duration of media playlist does not match expected 20.0
	is.True(p.HasPartialSegments())   // Media playlist should have partial segments

	for seqNo, psList := range segments {
		for partIndex := range psList {
			if partIndex > 0 && partIndex == len(psList)-1 {
				// ignore full segment
				continue
			}
			if seqNo == 0 {
				// ignore partial segment of first segment (they are removed)
				continue
			}

			partialSegment := p.PartialSegments[(seqNo-1)*4+partIndex]

			is.Equal(partialSegment.URI, psList[partIndex]) // Partial segment URI does not match expected
			is.Equal(partialSegment.SeqID, uint64(seqNo+1)) // Partial segment SeqID does not match expected
		}
	}

	p.SetPreloadHint("PART", "test05.2.m4s")

	partTargetDuration := p.PartTargetDuration
	serverControl := ServerControl{0.0, false, 0.0, partTargetDuration * 3, true}
	e = p.SetServerControl(&serverControl)
	is.NoErr(e) // Set server control should be successful

	// Output only partial segments from last 3 full segments
	expected := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-SERVER-CONTROL:PART-HOLD-BACK=3.006,CAN-BLOCK-RELOAD=YES
#EXT-X-PART-INF:PART-TARGET=1.002
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXTINF:4.000,
test00.m4s
#EXTINF:4.000,
test01.m4s
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test02.1.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test02.2.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test02.3.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test02.4.m4s"
#EXTINF:4.000,
test02.m4s
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test03.1.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test03.2.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test03.3.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test03.4.m4s"
#EXTINF:4.000,
test03.m4s
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test04.1.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test04.2.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test04.3.m4s"
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test04.4.m4s"
#EXTINF:4.000,
test04.m4s
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,URI="test05.1.m4s"
#EXT-X-PRELOAD-HINT:TYPE=PART,URI="test05.2.m4s"
`
	out := p.String()
	is.Equal(out, expected) // Encode media playlist does not match expected

	// Encode must not consume the partial segments, so encoding again gives the same result
	nrParts := len(p.PartialSegments)
	p.ResetCache()
	is.Equal(p.String(), expected)            // repeated Encode must give the same output
	is.Equal(len(p.PartialSegments), nrParts) // Encode must not consume partial segments
	p.ResetCache()
	is.Equal(p.String(), expected)            // a third Encode must also give the same output
	is.Equal(len(p.PartialSegments), nrParts) // Encode must not consume partial segments
}

// A decoded low-latency playlist must survive being encoded more than once, with all
// its EXT-X-PART tags intact.
func TestEncodeDecodedLowLatencyMediaPlaylistIdempotent(t *testing.T) {
	is := is.New(t)
	f, err := os.Open("sample-playlists/media-playlist-low-latency.m3u8")
	is.NoErr(err) // must open file
	defer f.Close()
	pl, listType, err := DecodeFrom(bufio.NewReader(f), true)
	is.NoErr(err)             // must decode playlist
	is.Equal(listType, MEDIA) // must be a media playlist
	p := pl.(*MediaPlaylist)

	nrParts := len(p.PartialSegments)
	is.Equal(nrParts, 10) // sample playlist has 10 EXT-X-PART tags

	p.ResetCache()
	first := p.Encode().String()
	is.Equal(strings.Count(first, "#EXT-X-PART:"), nrParts) // all partial segments must be written

	for i := 2; i <= 3; i++ {
		p.ResetCache()
		is.Equal(p.Encode().String(), first)      // repeated Encode must give the same output
		is.Equal(len(p.PartialSegments), nrParts) // Encode must not consume partial segments
	}
}

// Partial segments must be dropped as the end of the playlist moves forward, also when
// it moves by full segments only. Otherwise they linger for a stream that stops adding
// partial segments, and IsSegmentReady keeps reporting them as available.
func TestRemoveExpiredPartialsOnAppendSegment(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	e = p.Append("fileSequence0.ts", 6.0, "")
	is.NoErr(e) // Add segment to a media playlist should be successful
	e = p.AppendPartial("filePart1.1.ts", 1.5, true)
	is.NoErr(e) // Add partial segment to a media playlist should be successful
	e = p.AppendPartial("filePart1.2.ts", 1.5, true)
	is.NoErr(e) // Add partial segment to a media playlist should be successful

	is.Equal(len(p.PartialSegments), 2)             // both partial segments should be kept
	is.Equal(p.PartialSegments[0].SeqID, uint64(1)) // they belong to the next full segment
	is.True(p.IsSegmentReady("filePart1.1.ts"))     // partial segment should be ready

	// no more partial segments are added, so only the full segments move the end of
	// the playlist forward
	for i := 1; i <= 3; i++ {
		e = p.Append(fmt.Sprintf("fileSequence%d.ts", i), 6.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	is.Equal(len(p.PartialSegments), 2) // still within the last 3 full segments

	e = p.Append("fileSequence4.ts", 6.0, "")
	is.NoErr(e)                                  // Add segment to a media playlist should be successful
	is.Equal(len(p.PartialSegments), 0)          // expired partial segments should be removed
	is.True(!p.IsSegmentReady("filePart1.1.ts")) // expired partial segment should not be ready
}

func TestEncodePartialSegments(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(5, 10)
	is.NoErr(e)                  // Create media playlist should be successful
	p.PartTargetDuration = 1.002 // Set tag #EXT-X-PART-INF:PART-TARGET

	e = p.AppendSegment(&MediaSegment{
		SeqId:    0,
		URI:      "test00.m4s",
		Duration: 4.0,
		Title:    "",
		Offset:   0,
		Limit:    100})
	is.NoErr(e) // Add segment to a media playlist should be successful

	e = p.AppendPartialSegment(&PartialSegment{
		SeqID:       1,
		URI:         "test01.1.m4s",
		Duration:    1.0,
		Independent: true,
		Offset:      0,
		Limit:       100,
		Gap:         true,
	})
	is.NoErr(e) // Add partial segment to a media playlist should be successful

	p.PreloadHints = &PreloadHint{
		Type:   "PART",
		URI:    "test01.2.m4s",
		Offset: 0,
		Limit:  100,
	}

	partTargetDuration := p.PartTargetDuration
	serverControl := ServerControl{0.0, false, 0.0, partTargetDuration * 3, true}
	e = p.SetServerControl(&serverControl)
	is.NoErr(e) // Set server control should be successful

	// Output only partial segments from last 3 full segments.
	// The version is 4, since the playlist contains an EXT-X-BYTERANGE tag.
	expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-SERVER-CONTROL:PART-HOLD-BACK=3.006,CAN-BLOCK-RELOAD=YES
#EXT-X-PART-INF:PART-TARGET=1.002
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
test00.m4s
#EXT-X-PART:DURATION=1.000,INDEPENDENT=YES,GAP=YES,BYTERANGE="100@0",URI="test01.1.m4s"
#EXT-X-PRELOAD-HINT:TYPE=PART,URI="test01.2.m4s",BYTERANGE-START=0,BYTERANGE-LENGTH=100
`
	out := p.String()
	is.Equal(out, expected) // Encode media playlist does not match expected
}

// Byte range encoding omits "@0" only when the previous written segment carried a byte
// range on the same resource, since an omitted offset means "continue from the previous
// range" (rfc8216bis Section 4.4.4.2). Otherwise the range is anchored with an explicit
// offset, even when it is zero. Non-zero offsets are always written.
func TestEncodeMediaPlaylistByteRangeOffsets(t *testing.T) {
	t.Run("same_resource_continuation_omits_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 0)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 100) // starts right after the previous range
		is.NoErr(e)

		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:200
#EXTINF:4.000,
file.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("same_resource_restart_at_zero_keeps_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 0)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 0) // back to the start, not a continuation
		is.NoErr(e)

		// Omitting the offset here would move the range to byte 100.
		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:200@0
#EXTINF:4.000,
file.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("non_contiguous_same_resource_keeps_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 0)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 5000) // gap between the two ranges
		is.NoErr(e)

		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:200@5000
#EXTINF:4.000,
file.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("different_resource_anchors_zero_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("fileA.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 0)
		is.NoErr(e)

		e = p.Append("fileB.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 0)
		is.NoErr(e)

		// fileB.ts must keep @0: omitting it would make it a continuation of fileA.ts.
		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
fileA.ts
#EXT-X-BYTERANGE:200@0
#EXTINF:4.000,
fileB.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("previous_segment_without_byterange_anchors_zero_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("whole.ts", 4.0, "")
		is.NoErr(e)

		e = p.Append("ranged.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 0)
		is.NoErr(e)

		// There is no previous range to continue from, so @0 must be explicit.
		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXTINF:4.000,
whole.ts
#EXT-X-BYTERANGE:200@0
#EXTINF:4.000,
ranged.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("first_visible_segment_in_live_window_keeps_offset", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(2, 3)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 0)
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(200, 100)
		is.NoErr(e)

		e = p.Remove()
		is.NoErr(e)

		e = p.Append("file.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(300, 300)
		is.NoErr(e)

		// The range the second segment continued from is no longer in the window, so it
		// needs an explicit offset even though the resource is the same. The third segment
		// still continues from the second and can omit it.
		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:1
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:200@100
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:300
#EXTINF:4.000,
file.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("nonzero_offsets_always_qualified", func(t *testing.T) {
		is := is.New(t)
		p, e := NewMediaPlaylist(0, 5)
		is.NoErr(e)

		e = p.Append("a.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(100, 2048)
		is.NoErr(e)

		e = p.Append("b.ts", 4.0, "")
		is.NoErr(e)
		e = p.SetRange(150, 4096)
		is.NoErr(e)

		expected := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@2048
#EXTINF:4.000,
a.ts
#EXT-X-BYTERANGE:150@4096
#EXTINF:4.000,
b.ts
`
		is.Equal(p.String(), expected)
	})

	t.Run("roundtrip_preserves_omitted_offset", func(t *testing.T) {
		is := is.New(t)
		input := `#EXTM3U
#EXT-X-VERSION:4
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-BYTERANGE:100@0
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:200
#EXTINF:4.000,
file.ts
#EXT-X-BYTERANGE:300
#EXTINF:4.000,
file.ts
`
		p, listType, err := DecodeFrom(strings.NewReader(input), true)
		is.NoErr(err)
		is.Equal(listType, MEDIA)
		is.Equal(p.String(), input)
	})
}

func TestEncodeMediaPlaylistWithSkipUntil(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(10, 10)
	is.NoErr(e) // Create media playlist should be successful

	p.SetVersion(9)                   // Version 9 is required for EXT-X-SKIP tag
	p.SetDefaultMap("init.mp4", 0, 0) // Set init segment (will be ignored)
	var segDuration float64           // Duration of each segment
	for i := 0; i < 10; i++ {
		// throw in some varying segment durations to simulate real-world scenarios
		if (i < 4) && (i%2 != 0) {
			segDuration = 3.8
		} else {
			segDuration = 4.0
		}
		e = p.Append(fmt.Sprintf("test%02d.m4s", i), segDuration, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}

	skipped := uint64(6)
	canSkipUntil := float64(4.0 * skipped) // skip 6 segment
	holdBack := 4.0 * 3                    // hold back 3 segment
	serverControl := ServerControl{canSkipUntil, false, holdBack, 0.0, true}
	e = p.SetServerControl(&serverControl)
	is.NoErr(e) // Set server control should be successful

	{
		// Skipping 16 segments should fail
		// as winsize is 10 and there are at most 10 segments
		skipped := uint64(16)
		canSkipUntil := float64(4.0 * skipped)
		holdBack := 4.0 * 3
		serverControl := ServerControl{canSkipUntil, false, holdBack, 0.0, true}
		e = p.SetServerControl(&serverControl)
		is.True(e != nil) // Set server control should fail
	}

	expected := `#EXTM3U
#EXT-X-VERSION:9
#EXT-X-SERVER-CONTROL:CAN-SKIP-UNTIL=24.000,HOLD-BACK=12.000,CAN-BLOCK-RELOAD=YES
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-TARGETDURATION:4
#EXT-X-SKIP:SKIPPED-SEGMENTS=6
#EXTINF:4.000,
test06.m4s
#EXTINF:4.000,
test07.m4s
#EXTINF:4.000,
test08.m4s
#EXTINF:4.000,
test09.m4s
`
	out, err := p.EncodeWithSkip(skipped)
	is.NoErr(err)                    // Encode media playlist should be successful
	is.Equal(out.String(), expected) // Encode media playlist does not match expected
}

// Create new media playlist
// Add 10 segments to media playlist
// Test iterating over segments
func TestLoopSegmentsOfMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(3, 5)
	is.NoErr(e) // Create media playlist should be successful
	for i := 0; i < 5; i++ {
		e = p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	out := p.String()
	is.Equal(strings.Count(out, `#EXTINF:5.000,`), 3) // EXTINF not set to 5 on all segments
}

// Create new media playlist with capacity 5
// Add 5 segments and 5 unique keys
// Test correct keys set on correct segments
func TestEncryptionKeysInMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(5, 5)
	// Add 5 segments and set custom encryption key
	for i := uint(0); i < 5; i++ {
		uri := fmt.Sprintf("uri-%d", i)
		expected := &Key{
			Method:            "AES-128",
			URI:               uri,
			IV:                fmt.Sprintf("%d", i),
			Keyformat:         "identity",
			Keyformatversions: "1",
		}
		secondExpected := &Key{
			Method:            "SAMPLE-AES",
			URI:               uri,
			IV:                fmt.Sprintf("%d", i),
			Keyformat:         "com.apple.streamingkeydelivery",
			Keyformatversions: "1",
		}
		_ = p.Append(uri+".ts", 4, "")
		_ = p.SetKey(expected.Method, expected.URI, expected.IV, expected.Keyformat, expected.Keyformatversions)

		if i == 3 {
			_ = p.SetKey(secondExpected.Method, secondExpected.URI, secondExpected.IV,
				secondExpected.Keyformat, secondExpected.Keyformatversions)
		}

		is.True(len(p.Segments[i].Keys) != 0)      // Key was not set on segment
		is.Equal(p.Segments[i].Keys[0], *expected) // Key does not match expected
		if i == 3 {
			is.Equal(len(p.Segments[i].Keys), 2)             // Key was not set on segment
			is.Equal(p.Segments[i].Keys[1], *secondExpected) // Key does not match expected
		}
	}
}

func TestEncryptionKeyMethodNoneInMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, e := NewMediaPlaylist(5, 5)
	is.NoErr(e) // Create media playlist should be successful
	_ = p.Append("segment-1.ts", 4, "")
	_ = p.SetKey("AES-128", "key-uri", "iv", "identity", "1")
	_ = p.SetKey("SAMPLE-AES", "other-uri", "iv", "com.apple.streamingkeydelivery", "1")
	_ = p.Append("segment-2.ts", 4, "")
	_ = p.SetKey("NONE", "", "", "", "")
	expected := `#EXT-X-KEY:METHOD=NONE
#EXTINF:4.000,
segment-2.ts`
	is.True(strings.Contains(p.String(), expected)) // Key method NONE is not included in the playlist
}

// Create new media playlist
// Add 10 segments to media playlist
// Encode structure to HLS with integer target durations
func TestMediaPlaylistWithIntegerDurations(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(3, 10)
	for i := 0; i < 9; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.6, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	out := p.String()
	is.Equal(strings.Count(out, `#EXTINF:5.600,`), 3) // EXTINF not set to 5.600 on all segments
}

// Create new media playlist
// Add 9 segments to media playlist
// 11 times encode structure to HLS with integer target durations
// Last playlist must be empty
func TestMediaPlaylistWithEmptyMedia(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(3, 10)
	for i := 1; i < 10; i++ {
		err := p.Append(fmt.Sprintf("test%d.ts", i), 5.6, "")
		is.NoErr(err) // Add segment to a media playlist should be successful
	}
	for i := 1; i < 10; i++ {
		// fmt.Println(p.Encode().String())
		err := p.Remove()
		is.NoErr(err) // Remove segment from a media playlist should be successful
	}
	err := p.Remove()
	is.True(err != nil) // Remove segment from an empty media playlist should fail
	// TODO add check for buffers equality
}

// Create new media playlist with winsize == capacity
func TestMediaPlaylistWinsize(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(6, 6)
	for i := 1; i < 10; i++ {
		p.Slide(fmt.Sprintf("test%d.ts", i), 5.6, "")
	}
	is.Equal(p.Count(), uint(6)) // Count of segments does not match expected 6
	is.Equal(p.SeqNo, uint64(3)) // SeqNo of media playlist does not match expected 3
}

// Create new media playlist as sliding playlist.
// Close it.
func TestClosedMediaPlaylist(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(1, 10)
	for i := 0; i < 10; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add 10 segments to capacity 10 list should be successful
	}
	p.Close()
}

// Create new media playlist as sliding playlist.
func TestLargeMediaPlaylistWithParallel(t *testing.T) {
	is := is.New(t)
	testCount := 10
	expected, err := os.ReadFile("sample-playlists/media-playlist-large.m3u8")
	is.NoErr(err) // Read expected playlist should be successful
	// Fix potential CRLF issues on Windows
	expected = bytes.Replace(expected, []byte("\r\n"), []byte("\n"), -1)
	var wg sync.WaitGroup
	for i := 0; i < testCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f, err := os.Open("sample-playlists/media-playlist-large.m3u8")
			is.NoErr(err) // Open playlist file in parallel go routine should be successful
			p, err := NewMediaPlaylist(50000, 50000)
			is.NoErr(err) // Create media playlist in parallel go routine should be successful
			err = p.DecodeFrom(bufio.NewReader(f), true)
			is.NoErr(err) // Decode media playlist in parallel go routine should be successful

			actual := p.Encode().Bytes() // disregard output
			// Fix potential CRLF issues on Windows
			actual = bytes.Replace(actual, []byte("\r\n"), []byte("\n"), -1)
			is.Equal(expected, actual) // Expected playlist does not match actual
		}()
		wg.Wait()
	}
}

func TestMediaVersion(t *testing.T) {
	is := is.New(t)
	m, err := NewMediaPlaylist(3, 3)
	is.NoErr(err) // Create media playlist should be successful
	m.ver = 5
	is.Equal(m.Version(), uint8(5)) // Version does not match expected 5
}

func TestMediaSetVersion(t *testing.T) {
	is := is.New(t)
	m, _ := NewMediaPlaylist(3, 3)
	m.ver = 3
	is.Equal(m.Version(), uint8(3)) // Version does not match expected 3
	m.SetVersion(5)
	is.Equal(m.ver, uint8(5)) // Version does not match expected 5
}

func TestMediaWinSize(t *testing.T) {
	is := is.New(t)
	winSize := uint(3)
	m, err := NewMediaPlaylist(winSize, 3)
	is.NoErr(err)                  // Create media playlist should be successful
	is.Equal(m.WinSize(), winSize) // WinSize does not match expected 3
}

func TestMediaSetWinSize(t *testing.T) {
	is := is.New(t)
	m, _ := NewMediaPlaylist(3, 5)
	is.Equal(m.WinSize(), uint(3)) // WinSize does not match expected 3
	err := m.SetWinSize(5)
	is.NoErr(err)                  // Set winsize to 5 failed
	is.Equal(m.WinSize(), uint(5)) // WinSize does not match expected 5
	// Check winsize cannot exceed capacity
	err = m.SetWinSize(99999)
	is.True(err != nil) // Set winsize to 99999 did not fail
	// Ensure winsize didn't change
	is.Equal(m.WinSize(), uint(5)) // WinSize did not stay 5
}

func TestIndependentSegments(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	is.True(!m.IndependentSegments()) // independent segments not false by default
	m.SetIndependentSegments(true)
	is.True(m.IndependentSegments())                                     // independent segments not set  to true
	is.True(strings.Contains(m.String(), "#EXT-X-INDEPENDENT-SEGMENTS")) // independent segments not in playlist
}

// Create new media playlist
// Set default map
func TestStartTimeOffset(t *testing.T) {
	is := is.New(t)
	p, _ := NewMediaPlaylist(3, 5)
	p.StartTime = 3.4

	expected := `#EXT-X-START:TIME-OFFSET=3.4`
	is.True(strings.Contains(p.String(), expected)) // start time offset is not included in the playlist
}

func TestMediaPlaylist_Slide(t *testing.T) {
	is := is.New(t)
	m, e := NewMediaPlaylist(3, 4)
	is.NoErr(e) // NewMediaPlaylist failed

	_ = m.Append("t00.ts", 10, "")
	_ = m.Append("t01.ts", 10, "")
	_ = m.Append("t02.ts", 10, "")
	_ = m.Append("t03.ts", 10, "")
	is.Equal(m.Count(), uint(4)) // Count of segments not 4
	is.Equal(m.SeqNo, uint64(0)) // SeqNo of media playlist not 0
	var seqId, idx uint
	for idx, seqId = 0, 0; idx < 3; idx, seqId = idx+1, seqId+1 {
		segIdx := (m.head + idx) % m.capacity
		segUri := fmt.Sprintf("t%02d.ts", seqId)
		seg := m.Segments[segIdx]
		if seg.URI != segUri || seg.SeqId != uint64(seqId) {
			t.Errorf("Excepted segment: %s with SeqId: %v, got: %v/%v", segUri, seqId, seg.URI, seg.SeqId)
		}
	}

	m.Slide("t04.ts", 10, "")
	is.Equal(m.Count(), uint(4)) // Count of segments changed from 4
	is.Equal(m.SeqNo, uint64(1)) // SeqNo of media playlist not changed to 1
	for idx, seqId = 0, 1; idx < 3; idx, seqId = idx+1, seqId+1 {
		segIdx := (m.head + idx) % m.capacity
		segUri := fmt.Sprintf("t%02d.ts", seqId)
		seg := m.Segments[segIdx]
		if seg.URI != segUri || seg.SeqId != uint64(seqId) {
			t.Errorf("Excepted segment: %s with SeqId: %v, got: %v/%v", segUri, seqId, seg.URI, seg.SeqId)
		}
	}

	m.Slide("t05.ts", 10, "")
	m.Slide("t06.ts", 10, "")
	is.Equal(m.Count(), uint(4)) // Count of segments changed from 4
	is.Equal(m.SeqNo, uint64(3)) // SeqNo of media playlist not changed to 3
	for idx, seqId = 0, 3; idx < 3; idx, seqId = idx+1, seqId+1 {
		segIdx := (m.head + idx) % m.capacity
		segUri := fmt.Sprintf("t%02d.ts", seqId)
		seg := m.Segments[segIdx]
		if seg.URI != segUri || seg.SeqId != uint64(seqId) {
			t.Errorf("Excepted segment: %s with SeqId: %v, got: %v/%v", segUri, seqId, seg.URI, seg.SeqId)
		}
	}
}

// Create new master playlist without params
// Add media playlist
func TestNewMasterPlaylist(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8", p, VariantParams{})
}

// Create new master playlist without params
// Add media playlist with Alternatives
func TestNewMasterPlaylistWithAlternatives(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	audioUri := fmt.Sprintf("%s/rendition.m3u8", "800")
	audioAlt := &Alternative{
		GroupId:    "audio",
		URI:        audioUri,
		Type:       "AUDIO",
		Name:       "main",
		Default:    true,
		Autoselect: true,
		Language:   "english",
	}
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8", p, VariantParams{Alternatives: []*Alternative{audioAlt}})

	is.Equal(m.Version(), uint8(4)) // Version does not match expected 4
	expected := `#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="main",LANGUAGE="english",DEFAULT=YES,` +
		`AUTOSELECT=YES,URI="800/rendition.m3u8"`
	is.True(strings.Contains(m.String(), expected)) // Master playlist does not contain EXT-X-MEDIA
}

// Create new master playlist supporting CLOSED-CAPTIONS=NONE
func TestNewMasterPlaylistWithClosedCaptionEqNone(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()

	vp := &VariantParams{
		Bandwidth:  8000,
		Codecs:     "avc1",
		Resolution: "1280x720",
		Audio:      "audio0",
		Captions:   "NONE",
	}

	p, _ := NewMediaPlaylist(1, 1)
	m.Append("eng_rendition_rendition.m3u8", p, *vp)

	expected := "CLOSED-CAPTIONS=NONE"
	is.True(strings.Contains(m.String(), expected)) // master playlist lacks CLOSED-CAPTIONS=NONE
	// quotes need to be include if not eq NONE
	vp.Captions = "CC1"
	m2 := NewMasterPlaylist()
	m2.Append("eng_rendition_rendition.m3u8", p, *vp)
	expected = `CLOSED-CAPTIONS="CC1"`
	is.True(strings.Contains(m2.String(), expected)) // master playlist lacks CLOSED-CAPTIONS="CC1"
}

// Create new master playlist with params
// Add media playlist
func TestNewMasterPlaylistWithParams(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8", p, VariantParams{Bandwidth: 1500000, Resolution: "576x480"})
	is.Equal(len(m.Variants), 1) // Number of variants does not match expected 1
}

// Create new master playlist
// Add media playlist with existing query params in URI
// Append more query params and ensure it encodes correctly
func TestEncodeMasterPlaylistWithExistingQuery(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8?k1=v1&k2=v2", p, VariantParams{Bandwidth: 1500000, Resolution: "576x480"})
	m.Args = "k3=v3"
	is.True(strings.Contains(m.String(), `chunklist1.m3u8?k1=v1&k2=v2&k3=v3`)) //
}

// Create new master playlist
// Add media playlist
// Encode structures to HLS
func TestEncodeMasterPlaylist(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8", p, VariantParams{Bandwidth: 1500000, Resolution: "576x480"})
	m.Append("chunklist2.m3u8", p, VariantParams{Bandwidth: 1500000, Resolution: "576x480"})
	nrVariants := len(m.Variants)
	is.Equal(nrVariants, 2) // Number of variants does not match expected 2
}

// Create new master playlist with Name tag in EXT-X-STREAM-INF
func TestEncodeMasterPlaylistWithStreamInfName(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	for i := 0; i < 5; i++ {
		e := p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
		is.NoErr(e) // Add segment to a media playlist should be successful
	}
	m.Append("chunklist1.m3u8", p, VariantParams{Bandwidth: 3000000, Resolution: "1152x960", Name: "HD 960p"})

	is.Equal(m.Variants[0].Name, "HD 960p")                 //  Bad variant name
	is.True(strings.Contains(m.String(), `NAME="HD 960p"`)) // Master playlist does not contain Name in EXT-X-STREAM-INF
}

func TestEncodeMasterPlaylistWithCustomTags(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	customMTag := &MockCustomTag{
		name:          "#CustomMTag",
		encodedString: "#CustomMTag",
	}
	m.SetCustomTag(customMTag)

	encoded := m.String()
	expected := "#CustomMTag"

	is.True(strings.Contains(encoded, expected)) // Master playlist does not contain custom tag
}

func TestMasterVersion(t *testing.T) {
	is := is.New(t)
	m := NewMasterPlaylist()
	m.ver = 5
	is.Equal(m.Version(), uint8(5)) // Version does not match expected 5
	m.SetVersion(7)
	is.Equal(m.Version(), uint8(7)) // Version does not match expected 7
}

func TestKeyIsNotDuplicated(t *testing.T) {
	encoded := decodeEncode(t, "sample-playlists/media-playlist-with-key.m3u8")
	sampleAesCount := strings.Count(encoded, "#EXT-X-KEY:METHOD=SAMPLE-AES")
	if sampleAesCount != 1 {
		t.Errorf("Expected number of EXT-X-KEY with SAMPLE-AES method: 1 actual: %d", sampleAesCount)
	}
	aes128Count := strings.Count(encoded, "#EXT-X-KEY:METHOD=AES-128")
	if aes128Count != 1 {
		t.Errorf("Expected number of EXT-X-KEY with AES-128 method: 1 actual: %d", aes128Count)
	}
}

func decodeEncode(t *testing.T, fileName string) string {
	f, err := os.Open(fileName)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := DecodeFrom(bufio.NewReader(f), true)
	if err != nil {
		t.Fatal(err)
	}
	pp := p.(*MediaPlaylist)
	return pp.Encode().String()
}

// TestCalculateTargetDuration tests the calculation of the target duration.
// It should be rounded up to an integer if the version is 5 or lower.
// If should be rounded to nearest integer if the version is 6 or higher.
// With nrSlides, we check that it works when the circular buffer has wrapped around.
// With lockedTargetDur, we check that it works when the target duration is locked.
func TestCalculateTargetDuration(t *testing.T) {
	is := is.New(t)
	cases := []struct {
		desc            string
		hlsVersion      uint8
		segDur          float64
		nrSlides        uint
		lockedTargetDur uint
		wantedTargetDur uint
	}{
		{desc: "HLSv5Locked", hlsVersion: 5, segDur: 5.1, nrSlides: 1, lockedTargetDur: 4, wantedTargetDur: 4},
		{desc: "HLSv5", hlsVersion: 5, segDur: 5.1, nrSlides: 2, wantedTargetDur: 6},
		{desc: "HLSv6", hlsVersion: 6, segDur: 5.1, nrSlides: 2, wantedTargetDur: 5},
		{desc: "HLSv5Wrap", hlsVersion: 5, segDur: 5.1, nrSlides: 6, wantedTargetDur: 6},
		{desc: "HLSv6Wrap", hlsVersion: 6, segDur: 5.1, nrSlides: 6, wantedTargetDur: 6},
		{desc: "Zero segments", hlsVersion: 5, segDur: 5.1, nrSlides: 0, wantedTargetDur: 0},
		// rfc8216bis: EXT-X-TARGETDURATION value MUST be at least 1, so a sub-second
		// segment that would round down to 0 (HLS v6+) is raised to 1.
		{desc: "HLSv6SubSecond", hlsVersion: 6, segDur: 0.4, nrSlides: 1, wantedTargetDur: 1},
	}
	for _, c := range cases {
		t.Run(c.desc, func(t *testing.T) {
			p, err := NewMediaPlaylist(3, 5)
			if c.lockedTargetDur != 0 {
				p.SetTargetDuration(c.lockedTargetDur)
			}
			is.NoErr(err) // Create media playlist should be successful
			p.ver = c.hlsVersion
			for i := 0; i < int(c.nrSlides); i++ {
				segDur := c.segDur + 0.1*float64(i)
				p.Slide(fmt.Sprintf("test%d.ts", i), segDur, "")
			}
			is.Equal(p.TargetDuration, c.wantedTargetDur) // Target duration does not match expected
			if c.lockedTargetDur == 0 {
				calcTargetDur := p.CalculateTargetDuration(c.hlsVersion)
				is.Equal(calcTargetDur, c.wantedTargetDur) // Calculate target duration does not match expected
			}
		})
	}
}

// CalculateTargetDuration finds the longest segment also when the ring buffer is
// full, as for a decoded playlist with as many segments as its capacity.
func TestCalculateTargetDurationFullPlaylist(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(0, 3)
	is.NoErr(err)
	for i, d := range []float64{4.0, 6.0, 5.0} {
		is.NoErr(p.Append(fmt.Sprintf("s%d.ts", i), d, ""))
	}
	is.Equal(p.head, p.tail)                        // the ring buffer is full
	is.Equal(p.CalculateTargetDuration(3), uint(6)) // full ring buffer starting at index 0

	is.NoErr(p.Remove())
	is.NoErr(p.Append("s3.ts", 7.0, ""))
	is.Equal(p.head, p.tail)                        // the ring buffer is full again
	is.Equal(p.CalculateTargetDuration(3), uint(7)) // full ring buffer that wraps
}

// TestSetTargetDurationMinimum verifies that SetTargetDuration enforces the
// rfc8216bis rule that the EXT-X-TARGETDURATION value MUST be at least 1.
func TestSetTargetDurationMinimum(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(3, 5)
	is.NoErr(err) // Create media playlist should be successful
	p.SetTargetDuration(0)
	is.Equal(p.TargetDuration, uint(1)) // A target duration of 0 must be raised to 1
}

// Create new master and media playlist
// Add define to playlists
func TestAppendDefine(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		define   Define
		Expected string
	}{
		{Define{Name: "Define1", Type: VALUE, Value: "Value1"}, `#EXT-X-DEFINE:NAME="Define1",VALUE="Value1"` + "\n"},
		{Define{Name: "Define2", Type: IMPORT}, `#EXT-X-DEFINE:IMPORT="Define2"` + "\n"},
		{Define{Name: "Define3", Type: QUERYPARAM}, `#EXT-X-DEFINE:QUERYPARAM="Define3"` + "\n"},
	}

	for _, test := range tests {
		p := NewMasterPlaylist()
		e := p.AppendDefine(test.define)
		if test.define.Type != IMPORT {
			is.NoErr(e)
			is.True(strings.Contains(p.String(), test.Expected))
		}

		mp, e := NewMediaPlaylist(1, 1)
		is.NoErr(e) // Create media playlist should be successful
		mp.AppendDefine(test.define)
		is.True(strings.Contains(mp.String(), test.Expected))
	}
}

func TestIsPartOf(t *testing.T) {
	tests := []struct {
		partialSegUri string
		segUri        string
		expected      bool
	}{
		{"filePart249.1.m4s", "fileSequence249.m4s", true},
		{"filePart249.2.m4s", "fileSequence249.m4s", true},
		{"chunk249.1.m4s", "fileSequence249.m4s", true},
		{"filePart0249.1.m4s", "fileSequence249.m4s", true},

		{"filePart249.1.m4s", "fileSequence2490.m4s", false},
		{"filePart2490.1.m4s", "fileSequence249.m4s", false},
		{"filePart1249.1.m4s", "fileSequence249.m4s", false},
		{"filePart249.1.ts", "fileSequence249.m4s", false},
		{"filePart249.m4s", "fileSequence249.m4s", false},
		{"filePart249.m4s", "fileSequence249.1.m4s", false},
		{"filePart.1.m4s", "fileSequence249.m4s", false},
		{"filePart.1.m4s", "fileSequence.m4s", false},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%s_%s", test.partialSegUri, test.segUri), func(t *testing.T) {
			result := isPartOf(test.partialSegUri, test.segUri)
			if result != test.expected {
				t.Errorf("IsPartOf(%s, %s) = %v; want %v", test.partialSegUri, test.segUri, result, test.expected)
			}
		})
	}
}

func TestGetSequenceNum(t *testing.T) {
	tests := []struct {
		uriPrefix string
		num       uint64
		expected  bool
	}{
		{"fileSequence249", 249, true},
		{"fileSequence2490", 2490, true},
		{"fileSequence", 0, false},
		{"fileSequence249abc", 0, false},
		{"fileSequence249.1", 0, false},
		{"fileSequence0249", 249, true},
	}

	for _, test := range tests {
		t.Run(test.uriPrefix, func(t *testing.T) {
			num, result := getSequenceNum(test.uriPrefix)
			if result != test.expected || num != test.num {
				t.Errorf("getSequenceNum(%s) = %v, %d; want %v, %d", test.uriPrefix, result, num, test.expected, test.num)
			}
		})
	}
}

func TestSplitUriBy(t *testing.T) {
	tests := []struct {
		uri              string
		sep              string
		expectedRest     string
		expectedLastPart string
	}{
		{"fileSequence249.m4s", ".", "fileSequence249", "m4s"},
		{"fileSequence249.1.m4s", ".", "fileSequence249.1", "m4s"},
		{"fileSequence249", ".", "", ""},
		{"fileSequence249.m4s", "/", "", ""},
		{"fileSequence249.m4s", "Sequence", "file", "249.m4s"},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%s_%s", test.uri, test.sep), func(t *testing.T) {
			rest, lastPart := splitUriBy(test.uri, test.sep)
			if rest != test.expectedRest || lastPart != test.expectedLastPart {
				t.Errorf("splitUriBy(%s, %s) = %v, %v; want %v, %v", test.uri, test.sep, rest, lastPart, test.expectedRest, test.expectedLastPart)
			}
		})
	}
}

func TestMin(t *testing.T) {
	tests := []struct {
		a, b     uint
		expected uint
	}{
		{1, 2, 1},
		{2, 1, 1},
		{5, 5, 5},
		{0, 10, 0},
		{10, 0, 0},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("min(%d, %d)", test.a, test.b), func(t *testing.T) {
			result := min(test.a, test.b)
			if result != test.expected {
				t.Errorf("min(%d, %d) = %d; want %d", test.a, test.b, result, test.expected)
			}
		})
	}
}

func TestBufferSyncPool(t *testing.T) {

	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := getBuffer()
			defer putBuffer(&b)

			//Ensure it is empty
			if b.Len() != 0 {
				t.Error("buffer not empty")
			}
			b.WriteString("test")
		}()
	}
	wg.Wait()

}

func TestSegmentSyncPool(t *testing.T) {

	// Check that nil segments work
	var sNil *MediaSegment
	releaseSegment(sNil)

	// Test the segment pool
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := GetSegment()
			if s == nil {
				t.Error("segment is nil")
			}

			defer releaseSegment(s)

			//Ensure it is empty
			if s.SeqId != 0 {
				t.Error("segment not reset")
			}
			s.SeqId = 42
		}()
	}
	wg.Wait()

}

func TestSegmentSliceSyncPool(t *testing.T) {

	//Abuse the sync.Pool
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := getSegmentSlice(100)
			defer putSegmentSlice(&s)

			if len(s) != 100 {
				t.Error("length of segment slice is not as expected")
			}

			for _, sp := range s {
				if sp != nil {
					t.Error("segment not nil")
				}
			}
		}()
	}

	//Check that we can get a smaller slice from sync.Pool
	s := getSegmentSlice(10)
	if len(s) != 10 {
		t.Error("length of segment slice is not as expected")
	}
	for _, sp := range s {
		if sp != nil {
			t.Error("segment not nil")
		}
	}

	//Check that we can get a larger slice from sync.Pool
	s = getSegmentSlice(1000)
	if len(s) != 1000 {
		t.Error("length of segment slice is not as expected")
	}
	for _, sp := range s {
		if sp != nil {
			t.Error("segment not nil")
		}
	}

}

/******************************
 *  Code generation examples  *
 ******************************/

// Create new media playlist
// Add two segments, but to a window-limited list, so only the last is kept
// Print it
func ExampleNewMediaPlaylist_string() {
	// Set winsize to 1 so there will be only one segment in the playlist
	p, _ := NewMediaPlaylist(1, 2)
	defer p.ReleasePlaylist()
	_ = p.Append("test01.ts", 5.0, "")
	_ = p.Append("test02.ts", 6.0, "")
	fmt.Printf("%s\n", p)
	// The window holds test02.ts only, so EXT-X-MEDIA-SEQUENCE is its
	// sequence number 1, and not that of the dropped test01.ts.
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-MEDIA-SEQUENCE:1
	// #EXT-X-TARGETDURATION:6
	// #EXTINF:6.000,
	// test02.ts
}

// Create new media playlist
// Add two segments to media playlist
// Print it
func ExampleNewMediaPlaylist_stringWinsize0() {
	p, _ := NewMediaPlaylist(0, 2)
	defer p.ReleasePlaylist()
	_ = p.Append("test01.ts", 5.0, "")
	_ = p.Append("test02.ts", 6.0, "")
	fmt.Printf("%s\n", p)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-MEDIA-SEQUENCE:0
	// #EXT-X-TARGETDURATION:6
	// #EXTINF:5.000,
	// test01.ts
	// #EXTINF:6.000,
	// test02.ts
}

// Create new media playlist
// Add two segments to media playlist
// Print it
func ExampleNewMediaPlaylist_stringWinsize0VOD() {
	p, _ := NewMediaPlaylist(0, 2)
	defer p.ReleasePlaylist()
	_ = p.Append("test01.ts", 5.0, "")
	_ = p.Append("test02.ts", 6.0, "")
	p.Close()
	fmt.Printf("%s\n", p)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-MEDIA-SEQUENCE:0
	// #EXT-X-TARGETDURATION:6
	// #EXTINF:5.000,
	// test01.ts
	// #EXTINF:6.000,
	// test02.ts
	// #EXT-X-ENDLIST
}

// Create new master playlist
// Add media playlist
// Encode structures to HLS
func ExampleNewMasterPlaylist_string() {
	m := NewMasterPlaylist()
	p, _ := NewMediaPlaylist(3, 5)
	defer p.ReleasePlaylist()
	for i := 0; i < 5; i++ {
		_ = p.Append(fmt.Sprintf("test%d.ts", i), 5.0, "")
	}
	m.Append("chunklist1.m3u8", p, VariantParams{Bandwidth: 1500000, AverageBandwidth: 1500000,
		Resolution: "576x480", FrameRate: 25.000})
	m.Append("chunklist2.m3u8", p, VariantParams{Bandwidth: 1500000, AverageBandwidth: 1500000,
		Resolution: "576x480", FrameRate: 25.000})
	fmt.Printf("%s", m)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-STREAM-INF:BANDWIDTH=1500000,AVERAGE-BANDWIDTH=1500000,RESOLUTION=576x480,FRAME-RATE=25.000
	// chunklist1.m3u8
	// #EXT-X-STREAM-INF:BANDWIDTH=1500000,AVERAGE-BANDWIDTH=1500000,RESOLUTION=576x480,FRAME-RATE=25.000
	// chunklist2.m3u8
}

func ExampleNewMasterPlaylist_stringWithHLSv7() {
	m := NewMasterPlaylist()
	defer m.ReleasePlaylist()
	m.SetVersion(7)
	m.SetIndependentSegments(true)
	p, _ := NewMediaPlaylist(3, 5)
	m.Append("hdr10_1080/prog_index.m3u8", p, VariantParams{AverageBandwidth: 7964551, Bandwidth: 12886714, VideoRange: "PQ", Codecs: "hvc1.2.4.L123.B0", Resolution: "1920x1080", FrameRate: 23.976, Captions: "NONE", HDCPLevel: "TYPE-0"})
	m.Append("hdr10_1080/iframe_index.m3u8", p, VariantParams{Iframe: true, AverageBandwidth: 364552, Bandwidth: 905053, VideoRange: "PQ", Codecs: "hvc1.2.4.L123.B0", Resolution: "1920x1080", HDCPLevel: "TYPE-0"})
	fmt.Printf("%s", m)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:7
	// #EXT-X-INDEPENDENT-SEGMENTS
	// #EXT-X-STREAM-INF:BANDWIDTH=12886714,AVERAGE-BANDWIDTH=7964551,CODECS="hvc1.2.4.L123.B0",RESOLUTION=1920x1080,FRAME-RATE=23.976,HDCP-LEVEL=TYPE-0,VIDEO-RANGE=PQ,CLOSED-CAPTIONS=NONE
	// hdr10_1080/prog_index.m3u8
	// #EXT-X-I-FRAME-STREAM-INF:BANDWIDTH=905053,AVERAGE-BANDWIDTH=364552,CODECS="hvc1.2.4.L123.B0",RESOLUTION=1920x1080,HDCP-LEVEL=TYPE-0,VIDEO-RANGE=PQ,URI="hdr10_1080/iframe_index.m3u8"
}

func ExampleDecode_mediaPlaylistSegmentsSCTE35OATCLS() {
	f, _ := os.Open("sample-playlists/media-playlist-with-oatcls-scte35.m3u8")
	p, _, _ := DecodeFrom(bufio.NewReader(f), true)
	pp := p.(*MediaPlaylist)
	defer pp.ReleasePlaylist()
	fmt.Print(pp)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-MEDIA-SEQUENCE:0
	// #EXT-X-TARGETDURATION:10
	// #EXT-OATCLS-SCTE35:/DAlAAAAAAAAAP/wFAUAAAABf+/+ANgNkv4AFJlwAAEBAQAA5xULLA==
	// #EXT-X-CUE-OUT:15.000
	// #EXTINF:8.844,
	// media0.ts
	// #EXT-X-CUE-OUT-CONT:ElapsedTime=8.844,Duration=15.000,SCTE35=/DAlAAAAAAAAAP/wFAUAAAABf+/+ANgNkv4AFJlwAAEBAQAA5xULLA==
	// #EXTINF:6.156,
	// media1.ts
	// #EXT-X-CUE-IN
	// #EXTINF:3.844,
	// media2.ts
}

func ExampleMediaPlaylist_Segments_scte35_67_2014() {
	f, _ := os.Open("sample-playlists/media-playlist-with-scte35.m3u8")
	p, _, _ := DecodeFrom(bufio.NewReader(f), true)
	pp := p.(*MediaPlaylist)
	defer pp.ReleasePlaylist()
	fmt.Print(pp)
	// Output:
	// #EXTM3U
	// #EXT-X-VERSION:3
	// #EXT-X-MEDIA-SEQUENCE:0
	// #EXT-X-TARGETDURATION:10
	// #EXTINF:10.000,
	// media0.ts
	// #EXTINF:10.000,
	// media1.ts
	// #EXT-SCTE35:CUE="/DAIAAAAAAAAAAAQAAZ/I0VniQAQAgBDVUVJQAAAAH+cAAAAAA==",ID="123",TIME=123.120
	// #EXTINF:10.000,
	// media2.ts
}

// Range over segments of media playlist. Check for ring buffer corner
// cases.
func ExampleNewMediaPlaylist_getAllSegments() {
	m, _ := NewMediaPlaylist(3, 3)
	defer m.ReleasePlaylist()
	_ = m.Append("t00.ts", 10, "")
	_ = m.Append("t01.ts", 10, "")
	_ = m.Append("t02.ts", 10, "")
	for _, v := range m.GetAllSegments() {
		fmt.Printf("%s\n", v.URI)
	}
	_ = m.Remove()
	_ = m.Remove()
	_ = m.Remove()
	_ = m.Append("t03.ts", 10, "")
	_ = m.Append("t04.ts", 10, "")
	for _, v := range m.GetAllSegments() {
		fmt.Printf("%s\n", v.URI)
	}
	_ = m.Remove()
	_ = m.Remove()
	_ = m.Append("t05.ts", 10, "")
	_ = m.Append("t06.ts", 10, "")
	_ = m.Remove()
	_ = m.Remove()
	// empty because removed two elements
	for _, v := range m.GetAllSegments() {
		fmt.Printf("%s\n", v.URI)
	}
	_ = m.Append("t07.ts", 10, "")
	_ = m.Append("t08.ts", 10, "")
	_ = m.Append("t09.ts", 10, "")
	_ = m.Remove()
	_ = m.Append("t10.ts", 10, "")
	for _, v := range m.GetAllSegments() {
		fmt.Printf("%s\n", v.URI)
	}
	// Output:
	// t00.ts
	// t01.ts
	// t02.ts
	// t03.ts
	// t04.ts
	// t08.ts
	// t09.ts
	// t10.ts
}

// AllSegments iterates over all segments of a playlist, also those before the
// sliding window that Encode writes.
func ExampleMediaPlaylist_AllSegments() {
	p, _ := NewMediaPlaylist(2, 5)
	defer p.ReleasePlaylist()
	for i := 0; i < 4; i++ {
		_ = p.Append(fmt.Sprintf("seg%d.ts", i), 6, "")
	}
	for seg := range p.AllSegments() {
		fmt.Println(seg.SeqId, seg.URI)
	}
	// Output:
	// 0 seg0.ts
	// 1 seg1.ts
	// 2 seg2.ts
	// 3 seg3.ts
}

// AllSegments yields the segments of GetAllSegments, oldest first, also when the
// ring buffer is full or wraps past the end of the slice. It stops when the loop
// breaks and allocates nothing.
func TestAllSegments(t *testing.T) {
	is := is.New(t)
	p, err := NewMediaPlaylist(2, 4)
	is.NoErr(err)
	iterated := func() []string {
		var uris []string
		for seg := range p.AllSegments() {
			uris = append(uris, seg.URI)
		}
		return uris
	}
	listed := func() []string {
		var uris []string
		for _, seg := range p.GetAllSegments() {
			uris = append(uris, seg.URI)
		}
		return uris
	}

	is.Equal(iterated(), nil) // empty playlist
	is.Equal(listed(), nil)
	for i := 0; i < 2; i++ {
		is.NoErr(p.Append(fmt.Sprintf("s%d.ts", i), 6, ""))
	}
	is.Equal(iterated(), []string{"s0.ts", "s1.ts"})
	is.Equal(listed(), iterated())

	for i := 2; i < 4; i++ {
		is.NoErr(p.Append(fmt.Sprintf("s%d.ts", i), 6, ""))
	}
	is.Equal(p.head, p.tail) // the ring buffer is full
	is.Equal(iterated(), []string{"s0.ts", "s1.ts", "s2.ts", "s3.ts"})
	is.Equal(listed(), iterated())

	is.NoErr(p.Remove())
	is.NoErr(p.Remove())
	is.NoErr(p.Append("s4.ts", 6, ""))
	is.True(p.tail < p.head) // the segments wrap past the end of the slice
	is.Equal(iterated(), []string{"s2.ts", "s3.ts", "s4.ts"})
	is.Equal(listed(), iterated())

	n := 0
	for range p.AllSegments() {
		n++
		break
	}
	is.Equal(n, 1) // the iteration stops at break

	allocs := testing.AllocsPerRun(10, func() {
		for seg := range p.AllSegments() {
			_ = seg
		}
	})
	is.Equal(allocs, 0.0) // iterating allocates nothing
}

/****************
 *  Benchmarks  *
 ****************/

func BenchmarkEncodeMasterPlaylist(b *testing.B) {
	f, err := os.Open("sample-playlists/master.m3u8")
	if err != nil {
		b.Fatal(err)
	}
	p := NewMasterPlaylist()
	if err := p.DecodeFrom(bufio.NewReader(f), true); err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		p.ResetCache()
		_ = p.Encode() // disregard output
	}
}

func BenchmarkEncodeMediaPlaylist(b *testing.B) {
	f, err := os.Open("sample-playlists/media-playlist-large.m3u8")
	if err != nil {
		b.Fatal(err)
	}
	p, err := NewMediaPlaylist(50000, 50000)
	if err != nil {
		b.Fatalf("Create media playlist failed: %s", err)
	}
	if err = p.DecodeFrom(bufio.NewReader(f), true); err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		p.ResetCache()
		_ = p.Encode() // disregard output
	}
}

func BenchmarkCreateAndEncodeMediaPlaylist(b *testing.B) {
	testSize := 1000
	seg := MediaSegment{
		URI:      "http://example-domain.com/one/quite/long/example/segmenturl.mp4",
		Duration: 1,
	}
	for i := 0; i < b.N; i++ {
		p, _ := NewMediaPlaylist(0, uint(testSize))
		for j := 0; j < testSize; j++ {
			p.AppendSegment(&seg)
		}
		_ = p.Encode()
	}
}

func BenchmarkCreateAndEncodeMediaPlaylistPooled(b *testing.B) {
	testSize := 1000
	seg := MediaSegment{
		URI:      "http://example-domain.com/one/quite/long/example/segmenturl.mp4",
		Duration: 1,
	}
	for i := 0; i < b.N; i++ {
		p, _ := NewMediaPlaylist(0, uint(testSize))
		for j := 0; j < testSize; j++ {
			p.AppendSegment(&seg)
		}
		_ = p.Encode()
		p.ReleasePlaylist()
	}
}
