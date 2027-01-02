// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

// The capacity adapter's PDF pool named ag/gemini-helium-medium and
// ag/gemini-4-hydrogen-medium, but neither passed the capability table
// (helium fell to *gemini* vision-only, *gemini-4* had no PDF), so the
// adapter injected nobody and a PDF sent to a text combo failed with a
// 400 from the text head. Both models were probed live reading a PDF
// exactly (2027-01-01); the table was wrong, not the models.
func TestGeminiHeliumHydrogenPDFCapabilities(t *testing.T) {
	helium := GetCapabilitiesForModel("ag", "gemini-helium-medium")
	if !helium.Vision || !helium.PDF {
		t.Errorf("gemini-helium-medium caps = %+v, want Vision+PDF", helium)
	}
	// Audio/video stay unclaimed for helium: hydrogen is the probed lane
	// and the adapter routes by this table.
	if helium.AudioInput || helium.VideoInput {
		t.Errorf("gemini-helium-medium caps = %+v, want no AudioInput/VideoInput claim", helium)
	}

	hydrogen := GetCapabilitiesForModel("ag", "gemini-4-hydrogen-medium")
	if !hydrogen.Vision || !hydrogen.PDF || !hydrogen.AudioInput || !hydrogen.VideoInput {
		t.Errorf("gemini-4-hydrogen-medium caps = %+v, want Vision+PDF+AudioInput+VideoInput", hydrogen)
	}
}
