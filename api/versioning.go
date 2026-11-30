package api

import (
	"slices"
	"strings"

	"github.com/progresshans/godj/web"
)

// PathVersions declares the supported URL segments for one API subtree.
// The default is an explicit version. Select("") resolves that canonical mount.
type PathVersions struct {
	names  []string
	mounts map[string]PathVersion
}

// PathVersion scopes route registration and reversal to the same version.
// Its zero value keeps a separately mounted unversioned API's names and paths.
type PathVersion struct {
	root, value, qualifier string
}

func NewPathVersions(root, defaultVersion string, additional ...string) (PathVersions, error) {
	if _, err := web.DescribeRoutePrefix(root, root); err != nil {
		return PathVersions{}, &Error{Code: FailureInvalidConfig, Field: "versions.root", Detail: "a static API subtree ending in slash is required", Cause: err}
	}
	names := append([]string{defaultVersion}, additional...)
	result := PathVersions{names: names, mounts: make(map[string]PathVersion, len(names))}
	for _, value := range names {
		if value == "" || value == "." || value == ".." {
			return PathVersions{}, invalidVersion()
		}
		if _, exists := result.mounts[value]; exists {
			return PathVersions{}, &Error{Code: FailureInvalidConfig, Field: "versions", Detail: "duplicate version"}
		}
		var qualifier strings.Builder
		qualifier.WriteString("version-")
		for i := 0; i < len(value); i++ {
			c := value[i]
			switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-':
				qualifier.WriteByte(c)
			case c == '.', c == '_', c == '~':
				// Encode the other URL-unreserved bytes distinctly in a Web route name.
				const hex = "0123456789abcdef"
				qualifier.WriteByte('_')
				qualifier.WriteByte(hex[c>>4])
				qualifier.WriteByte(hex[c&15])
			default:
				return PathVersions{}, invalidVersion()
			}
		}
		if _, err := web.DescribeRoutePath(root + value + "/"); err != nil {
			return PathVersions{}, &Error{Code: FailureInvalidConfig, Field: "versions", Detail: "version path exceeds the routing limits", Cause: err}
		}
		// The encoded version never contains two adjacent underscores.
		qualifier.WriteString("__")
		result.mounts[value] = PathVersion{root: root, value: value, qualifier: qualifier.String()}
	}
	return result, nil
}

func invalidVersion() error {
	return &Error{Code: FailureInvalidConfig, Field: "versions", Detail: "a version must be one non-dot URL-unreserved segment"}
}

// Names returns a detached list in declaration order, with the default first.
func (s PathVersions) Names() []string { return slices.Clone(s.names) }

func (s PathVersions) Select(name string) (PathVersion, bool) {
	if name == "" && len(s.names) > 0 {
		name = s.names[0]
	}
	v, ok := s.mounts[name]
	return v, ok
}

func (v PathVersion) Value() string { return v.value }

func (v PathVersion) routeName(name string) (string, error) {
	label, local, err := web.SplitRouteName(name)
	if err != nil {
		return "", err
	}
	return label + ":" + v.qualifier + local, nil
}

// Route projects the original absolute declaration into this version's
// subtree and app namespace. Method, path converters and handler are retained.
func (v PathVersion) Route(route web.Route) (web.Route, error) {
	name, err := v.routeName(route.Name)
	if err != nil {
		return web.Route{}, err
	}
	if v.value != "" {
		coverage, err := web.DescribeRoutePrefix(route.Path, v.root)
		if err != nil || !coverage.All || !strings.HasPrefix(route.Path, v.root) {
			return web.Route{}, &Error{Code: FailureInvalidConfig, Field: "version.route", Detail: "the entire route must lie in the versioned subtree", Cause: err}
		}
		route.Path = v.root + v.value + "/" + strings.TrimPrefix(route.Path, v.root)
	}
	if _, err := web.DescribeRoutePath(route.Path); err != nil {
		return web.Route{}, err
	}
	route.Name = name
	return route, nil
}

// Reverse resolves the named operation on the same mount, including typed
// path arguments. Use it for Location and pagination links.
func (v PathVersion) Reverse(request *web.Request, name string, args ...web.ReverseArgument) (string, error) {
	name, err := v.routeName(name)
	if err != nil {
		return "", err
	}
	return request.ReverseWith(name, args...)
}
