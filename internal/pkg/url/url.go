package url

import netUrl "net/url"

func IsUrl(str string) bool {
	u, err := netUrl.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
