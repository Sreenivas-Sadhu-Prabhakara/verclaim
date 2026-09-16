package domain

// The site codes.
//
// A code is a promise: it identifies the same declaration site in every version
// of this app, so a script that greps for one keeps working and an entry
// somebody edited keeps its identity. A code is never reused for a different
// site and never renamed to mean something else.
//
// The prefix says which ecosystem the shipped catalogue puts the site in. The
// prefix is a mnemonic only: the ecosystem that counts is the one in the
// catalogue row, which a reader may have changed.
const (
	// Node.js.
	SiteNodeNvmrc          = "NODE-NVMRC"
	SiteNodeVersionFile    = "NODE-VERSION-FILE"
	SiteNodeToolVersions   = "NODE-TOOL-VERSIONS"
	SiteNodeMise           = "NODE-MISE"
	SiteNodeVolta          = "NODE-VOLTA"
	SiteNodeEngines        = "NODE-ENGINES"
	SiteNodePackageManager = "NODE-PACKAGE-MANAGER"
	SiteNodeDockerImage    = "NODE-DOCKER-IMAGE"
	SiteNodeWorkflow       = "NODE-WORKFLOW"
	SiteNodeNetlify        = "NODE-NETLIFY"

	// Python.
	SitePythonVersionFile  = "PY-VERSION-FILE"
	SitePythonToolVersions = "PY-TOOL-VERSIONS"
	SitePythonMise         = "PY-MISE"
	SitePythonRequires     = "PY-REQUIRES-PYTHON"
	SitePythonSetupCfg     = "PY-SETUP-CFG"
	SitePythonDockerImage  = "PY-DOCKER-IMAGE"
	SitePythonWorkflow     = "PY-WORKFLOW"
	SitePythonNetlify      = "PY-NETLIFY"

	// Go.
	SiteGoVersionFile  = "GO-VERSION-FILE"
	SiteGoToolVersions = "GO-TOOL-VERSIONS"
	SiteGoMise         = "GO-MISE"
	SiteGoModLanguage  = "GO-MOD-LANGUAGE"
	SiteGoModToolchain = "GO-MOD-TOOLCHAIN"
	SiteGoDockerImage  = "GO-DOCKER-IMAGE"
	SiteGoWorkflow     = "GO-WORKFLOW"
	SiteGoNetlify      = "GO-NETLIFY"
)

// AllSiteCodes is every code a detector in this package can produce, in the
// order the catalogue ships them. It exists so that a test can assert the
// catalogue and the detectors have not drifted apart: a catalogue row with no
// detector is a promise nothing keeps, and a detector with no catalogue row
// produces a row that cannot be explained, re-ranked or switched off.
var AllSiteCodes = []string{
	SiteNodeNvmrc,
	SiteNodeVersionFile,
	SiteNodeToolVersions,
	SiteNodeMise,
	SiteNodeVolta,
	SiteNodeEngines,
	SiteNodePackageManager,
	SiteNodeDockerImage,
	SiteNodeWorkflow,
	SiteNodeNetlify,

	SitePythonVersionFile,
	SitePythonToolVersions,
	SitePythonMise,
	SitePythonRequires,
	SitePythonSetupCfg,
	SitePythonDockerImage,
	SitePythonWorkflow,
	SitePythonNetlify,

	SiteGoVersionFile,
	SiteGoToolVersions,
	SiteGoMise,
	SiteGoModLanguage,
	SiteGoModToolchain,
	SiteGoDockerImage,
	SiteGoWorkflow,
	SiteGoNetlify,
}

// ToolGoToolchain is the tool name a go.mod toolchain line pins. It is spelled
// out rather than left as "go" so that a toolchain pin is never compared with
// the language minimum on the line above it: the two say different things, and
// a repository where they differ is normal.
const ToolGoToolchain = "go-toolchain"
