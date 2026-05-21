package dns

// DNSServer describes a public recursive resolver used for propagation checks.
type DNSServer struct {
	Name     string
	Region   string
	Country  string
	IP       string
	Provider string
}

// DefaultServers is the curated list of global public DNS resolvers.
var DefaultServers = []DNSServer{
	{Name: "Google Public DNS", Region: "USA East", Country: "US", IP: "8.8.8.8", Provider: "Google"},
	{Name: "Google Public DNS", Region: "USA West", Country: "US", IP: "8.8.4.4", Provider: "Google"},
	{Name: "OpenDNS", Region: "USA East", Country: "US", IP: "208.67.222.222", Provider: "Cisco OpenDNS"},
	{Name: "OpenDNS", Region: "USA West", Country: "US", IP: "208.67.220.220", Provider: "Cisco OpenDNS"},
	{Name: "Quad9", Region: "USA", Country: "US", IP: "9.9.9.9", Provider: "Quad9"},
	{Name: "Quad9", Region: "USA", Country: "US", IP: "149.112.112.112", Provider: "Quad9"},
	{Name: "Cloudflare", Region: "Europa", Country: "EU", IP: "1.1.1.1", Provider: "Cloudflare"},
	{Name: "Cloudflare", Region: "Europa", Country: "EU", IP: "1.0.0.1", Provider: "Cloudflare"},
	{Name: "Quad9", Region: "Europa", Country: "EU", IP: "9.9.9.9", Provider: "Quad9"},
	{Name: "Yandex DNS", Region: "Europa", Country: "RU", IP: "77.88.8.8", Provider: "Yandex"},
	{Name: "Yandex DNS", Region: "Europa", Country: "RU", IP: "77.88.8.1", Provider: "Yandex"},
	{Name: "Comodo Secure DNS", Region: "Europa", Country: "EU", IP: "8.26.56.26", Provider: "Comodo"},
	{Name: "AliDNS", Region: "Asia", Country: "CN", IP: "223.5.5.5", Provider: "Alibaba"},
	{Name: "AliDNS", Region: "Asia", Country: "CN", IP: "223.6.6.6", Provider: "Alibaba"},
	{Name: "DNSPod", Region: "Asia", Country: "CN", IP: "119.29.29.29", Provider: "DNSPod"},
	{Name: "114 DNS", Region: "Asia", Country: "CN", IP: "114.114.114.114", Provider: "114DNS"},
	{Name: "Cloudflare", Region: "Oceania", Country: "AU", IP: "1.0.0.1", Provider: "Cloudflare"},
	{Name: "Google Public DNS", Region: "Oceania", Country: "AU", IP: "8.8.8.8", Provider: "Google"},
	{Name: "OpenDNS", Region: "Sud America", Country: "BR", IP: "177.53.139.5", Provider: "Cisco OpenDNS"},
	{Name: "OpenDNS", Region: "Sud America", Country: "BR", IP: "177.53.130.5", Provider: "Cisco OpenDNS"},
	{Name: "Neustar UltraDNS", Region: "Africa/Middle East", Country: "ZA", IP: "156.154.70.1", Provider: "Neustar"},
	{Name: "Neustar UltraDNS", Region: "Africa/Middle East", Country: "ZA", IP: "156.154.71.1", Provider: "Neustar"},
	{Name: "Level3", Region: "USA", Country: "US", IP: "4.2.2.1", Provider: "Level3"},
	{Name: "Level3", Region: "USA", Country: "US", IP: "4.2.2.2", Provider: "Level3"},
}
