## Fixed
- The PDF capacity-adapter pool no longer injects nobody: `*gemini-4*` now claims PDF and a `*gemini-helium*` row claims Vision+PDF (both probed live reading a PDF exactly), so a PDF sent to a text combo is routed to helium/hydrogen instead of failing with a 400 from the text head. Helium audio/video stay unclaimed — hydrogen is the probed lane for those.

## Verification
- `TestGeminiHeliumHydrogenPDFCapabilities` pins the table rows; the capacity-adapter pool table gains a pdf case pinning helium+hydrogen injection ahead of a text model.
