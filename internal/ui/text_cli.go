package ui

import "fmt"

const (
	cliStatusTitle             = "Android CLI"
	cliStatusChecking          = "Checking Android CLI…"
	cliStatusFound             = "✓ Android CLI found"
	cliStatusMissing           = "✗ Android CLI not found"
	cliStatusUnsupported       = "✗ Android CLI unsupported"
	cliToolsTitle              = "Tools"
	cliScreenshotsName         = "Screenshots"
	cliScreenshotsSubtitle     = "Compose @Preview"
	cliScreenshotsDisabled     = "disabled"
	cliReasonChecking          = "Waiting for the Android CLI check"
	cliReasonMissing           = "Android CLI is not installed"
	cliReasonUnsupported       = "Android CLI is too old for Compose previews"
	cliReasonFoundUnchecked    = "Android CLI preview support has not been checked yet"
	cliInstallLabel            = "Install: "
	cliUpgradeLabel            = "Upgrade: "
	cliDocsLabel               = "Docs: "
	cliMissingExplanation      = "Install Android CLI to render Compose @Preview functions."
	cliUnsupportedExplanation  = "Upgrade Android CLI to render Compose @Preview functions."
	cliRecheckHint             = "After installing, press [R] to recheck."
	cliAfterUpgradeRecheckHint = "After upgrading, press [R] to recheck."

	previewEmpty            = "No Compose @Preview functions found in this project"
	previewEmptyHint        = "Add @Preview functions to a Compose screen, then rescan with [R]."
	previewGeneratedMarker  = "✓ generated"
	previewRenderCanceled   = "Render canceled"
	previewOpenMissing      = "No generated images yet · press [Enter] to render"
	previewOpened           = "Folder opened"
	previewOpeningFolder    = "Opening folder…"
	previewOpenFailedPrefix = "Could not open folder: "
	previewRenderedOpening  = "Rendered · opening folder…"
	previewRenderFailedHint = " · press [L] for the full log"
	previewScanFailedStatus = "Some modules failed · retry with [R] or open the log [L]"
	previewNoImage          = "No preview image was generated"
	previewNoModules        = "No Android modules to scan"
	previewScanningStart    = "Scanning previews…"

	hintRender     = "render and open"
	hintRegenerate = "regenerate"
	hintRescan     = "rescan"
)

func previewScanning(index, total int, module string) string {
	return fmt.Sprintf("Scanning %d/%d: %s", index, total, module)
}

func previewRendering(fqn string) string {
	return "Rendering " + fqn
}

func previewFoundLine(version, path string) string {
	line := cliStatusFound
	if version != "" {
		line += " · " + version
	}
	if path != "" {
		line += " · " + path
	}
	return line
}

func previewUnsupportedLine(version, path string) string {
	line := cliStatusUnsupported
	if version != "" {
		line += " · " + version
	}
	if path != "" {
		line += " · " + path
	}
	return line
}

func previewFailureStatus(reason string) string {
	return reason + previewRenderFailedHint
}

func previewOpenFailedStatus(err error) string {
	return previewOpenFailedPrefix + sanitizeText(err.Error())
}

func previewGeneratedLabel(count int) string {
	if count > 1 {
		return fmt.Sprintf("%s · %d", previewGeneratedMarker, count)
	}
	return previewGeneratedMarker
}
