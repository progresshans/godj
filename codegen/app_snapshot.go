package codegen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Each companion declares an intrinsic ABI marker. An importing project
// references all four, so an old or mixed companion cannot compile merely
// because the main model file is current. Host identity is not part of it.
func appSnapshotDigest(schemaHash string) string {
	payload := strings.Join([]string{
		"godj/generated-app/v1", schemaHash, GeneratorVersion,
		RelationMetadataGeneratorVersion, RelationObjectGeneratorVersion,
		RelationProjectionGeneratorVersion,
	}, "\x00")
	digest := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(digest[:])
}

func appSnapshotMarker(schemaHash string, part appCompanion) string {
	return fmt.Sprintf("GoDjAppPart%d_%s", part, appSnapshotDigest(schemaHash))
}

// A local app depends only on its package name, schema and app generators.
// Its owner, package location and neighbours belong to the project binding.
func (app preparedProjectApp) snapshotMarker() string {
	// The bridge imports by explicit alias. Include the actual package name
	// so a complete app from before a package rename cannot pass that check.
	input := "godj/owned-app/v1\x00" + app.Package.PackageName + "\x00" + appSnapshotDigest(app.hash)
	sum := sha256.Sum256([]byte(input))
	return "GoDjAppSnapshot_" + hex.EncodeToString(sum[:])
}

// AppSnapshotMarkers returns the compile-time identities for the four current
// generated app companions, in main/metadata/object/projection order. The
// schema hash comes from normalized IR or a validated generation manifest.
func AppSnapshotMarkers(schemaHash string) [4]string {
	var result [4]string
	for part := appMain; part <= appProjection; part++ {
		result[part] = appSnapshotMarker(schemaHash, part)
	}
	return result
}
