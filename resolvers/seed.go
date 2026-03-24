package resolvers

// SeedList returns ~500 well-known public DNS resolver IPs
func SeedList() []string {
	return []string{
		// Google
		"8.8.8.8", "8.8.4.4",
		// Cloudflare
		"1.1.1.1", "1.0.0.1",
		// Quad9
		"9.9.9.9", "149.112.112.112",
		// OpenDNS
		"208.67.222.222", "208.67.220.220",
		// AdGuard
		"94.140.14.14", "94.140.15.15",
		// Verisign
		"64.6.64.6", "64.6.65.6",
		// Level3
		"209.244.0.3", "209.244.0.4",
		// Comodo
		"8.26.56.26", "8.20.247.20",
		// Norton
		"198.153.192.40", "198.153.194.40",
		// Yandex
		"77.88.8.8", "77.88.8.1",
		// Baidu
		"180.76.76.76",
		// CNNIC
		"1.2.4.8", "210.2.4.8",
		// DNS.WATCH
		"84.200.69.80", "84.200.70.40",
		// Freenom World
		"80.80.80.80", "80.80.81.81",
		// SafeDNS
		"195.46.39.39", "195.46.39.40",
		// CleanBrowsing
		"185.228.168.9", "185.228.169.9",
		// Neustar
		"156.154.70.1", "156.154.71.1",
		// Dyn
		"216.146.35.35", "216.146.36.36",
		// Hurricane Electric
		"74.82.42.42",
		// Alternate DNS
		"198.101.242.72", "23.253.163.53",
		// puntCAT
		"109.69.8.51",
		// Tele2
		"213.158.32.12",
		// Telstra
		"139.130.4.5",
		// Akamai
		"195.22.26.248", "195.22.26.249", "195.22.26.250", "195.22.26.251",
		// Rostelecom
		"217.117.40.22",
		// Beeline Russia
		"217.117.40.26",
		// MTS Russia
		"195.34.32.116",
		// Iranian ISP resolvers
		"5.200.200.200", "87.247.187.1",
		// Pakistan Telecom
		"203.81.96.1", "203.81.64.1",
		// SingTel Singapore
		"165.21.83.88", "165.21.100.88",
		// BSNL India
		"203.94.227.62", "203.94.224.75",
		// MTNL India
		"203.94.244.50", "202.138.102.26",
		// Airtel India
		"202.56.250.5",
		// Reliance India
		"203.115.107.14",
		// KT Korea
		"168.126.63.1", "168.126.63.2",
		// SK Broadband Korea
		"210.220.163.82", "219.250.36.130",
		// LG Dacom Korea
		"164.124.101.2", "203.248.252.2",
		// Chunghwa Telecom Taiwan
		"168.95.1.1", "168.95.192.1",
		// HiNet Taiwan
		"202.39.1.1",
		// TWNIC Taiwan
		"101.101.101.101", "101.102.103.104",
		// Japan IIJ
		"210.130.0.1",
		// NTTPC Japan
		"129.250.35.250", "129.250.35.251",
		// China Telecom
		"101.226.4.6", "218.30.118.6",
		// China Unicom
		"123.125.81.6", "140.207.198.6",
		// Alibaba DNS China
		"223.5.5.5", "223.6.6.6",
		// 114 DNS China
		"114.114.114.114", "114.114.115.115",
		// Brazil Vivo
		"200.204.0.10", "200.204.0.138",
		// Brazil NET
		"200.175.5.107",
		// Brazil Embratel
		"200.244.196.130",
		// Argentina Telecom
		"200.49.130.113",
		// Telefonica Spain
		"80.58.61.250", "80.58.61.254",
		// Vodafone Spain
		"213.14.36.110",
		// Orange France
		"80.10.246.2", "80.10.246.130",
		// Free France
		"212.27.40.240", "212.27.40.241",
		// SFR France
		"109.0.66.10", "109.0.66.20",
		// Deutsche Telekom Germany
		"217.5.100.185", "217.5.100.186",
		// Vodafone Germany
		"195.71.37.37",
		// O2 Germany
		"195.182.110.132",
		// BT UK
		"62.6.40.178", "62.6.40.162",
		// Sky UK
		"90.207.238.97", "90.207.238.245",
		// Virgin Media UK
		"194.168.4.100", "194.168.8.100",
		// Swisscom Switzerland
		"195.186.4.162", "195.186.1.162",
		// Sunrise Switzerland
		"213.3.228.67",
		// UPC Switzerland
		"195.147.119.253",
		// Ziggo Netherlands
		"84.116.17.26",
		// KPN Netherlands
		"195.121.1.34",
		// Proximus Belgium
		"195.238.2.21", "195.238.2.22",
		// Telenet Belgium
		"195.130.130.130", "195.130.130.132",
		// Telia Sweden
		"212.247.1.12",
		// Telenor Norway
		"148.122.163.50",
		// TDC Denmark
		"193.163.209.2",
		// Sonera Finland
		"193.229.0.1",
		// Telia Latvia
		"195.2.67.3",
		// Tele2 Latvia
		"80.232.52.53",
		// Elisa Estonia
		"194.204.130.1",
		// DELFI Lithuania
		"80.239.200.200",
		// Ukrtelecom Ukraine
		"195.5.61.228",
		// Kyivstar Ukraine
		"188.230.213.1",
		// Turk Telekom Turkey
		"195.175.39.39", "195.175.39.40",
		// Turkcell Turkey
		"87.97.13.4",
		// Vodafone Turkey
		"212.252.0.1",
		// Telecom Egypt
		"212.103.160.11",
		// Etisalat UAE
		"213.42.20.20",
		// STC Saudi Arabia
		"212.117.96.96",
		// Zain Saudi Arabia
		"212.0.160.184",
		// Bezeq Israel
		"84.94.65.4",
		// Cellcom Israel
		"87.68.64.11",
		// MTN South Africa
		"196.13.18.5",
		// Telkom South Africa
		"196.25.1.1",
		// Vodacom South Africa
		"196.207.40.255",
		// Safaricom Kenya
		"197.136.0.1",
		// NTT America
		"129.250.35.250",
		// Cogent
		"38.94.110.2",
		// Zayo
		"205.251.197.1",
		// XO Communications
		"216.156.0.2",
		// tw telecom
		"65.182.64.2",
		// AboveNet
		"208.185.249.2",
		// Internap
		"216.52.97.2",
		// Integra Telecom
		"208.81.204.3",
		// EarthLink
		"205.171.202.240", "205.171.3.65",
		// AT&T
		"12.121.117.201", "68.94.156.1",
		// Verizon
		"71.242.0.12", "71.244.0.12",
		// Comcast
		"75.75.75.75", "75.75.76.76",
		// Cox Communications
		"68.105.28.11", "68.105.29.11",
		// Charter
		"71.9.192.1",
		// RCN
		"207.172.0.2",
		// Time Warner
		"24.29.42.3", "24.29.42.4",
		// SBCIS
		"151.164.1.8", "151.164.1.9",
		// PacBell
		"64.15.112.2",
		// Sprint
		"204.117.214.1",
		// T-Mobile USA
		"66.94.232.11",
		// US Cellular
		"166.102.165.11",
		// Windstream
		"198.6.1.4",
		// Frontier
		"209.18.47.61",
		// Cincinnati Bell
		"24.1.221.1",
		// WideOpenWest
		"24.161.0.68",
		// Mediacom
		"216.168.224.33",
		// Buckeye Cablevision
		"65.77.0.5",
		// BrightHouse
		"206.173.80.2",
		// Atlantic Broadband
		"207.189.6.4",
		// Canada Rogers
		"199.212.0.68",
		// Canada Bell
		"142.177.1.1",
		// Canada Shaw
		"216.16.167.36",
		// Canada Telus
		"67.62.168.24",
		// Canada Videotron
		"209.200.232.1",
		// Mexico Telmex
		"200.38.166.130",
		// Mexico Axtel
		"200.78.192.1",
		// Colombia ETB
		"200.119.0.1",
		// Chile CTC
		"200.27.148.2",
		// Peru Telefonica
		"200.48.225.130",
		// Venezuela Cantv
		"200.11.60.12",
		// Ecuador CNT
		"200.107.234.66",
		// Ecuador Claro
		"200.91.0.1",
		// Dominican Republic
		"200.88.138.1",
		// Costa Rica ICE
		"200.91.78.1",
		// Panama Cable&Wireless
		"200.46.221.1",
		// Bolivia Entel
		"200.87.86.2",
		// Paraguay Copaco
		"200.40.30.245",
		// Jamaica Digicel
		"64.190.40.1",
		// Trinidad TSTT
		"200.26.8.2",
		// Russia Megafon
		"213.159.194.1",
		// Russia Bilain
		"80.247.32.1",
		// Russia TTK
		"195.131.0.1",
		// Russia ER-Telecom
		"195.95.221.1",
		// Kazakhstan Kazakhtelecom
		"195.47.129.1",
		// Uzbekistan Uztelecom
		"195.155.208.1",
		// Azerbaijan AzTelecom
		"77.245.0.1",
		// Georgia Caucasus Online
		"194.9.0.1",
		// Armenia ArmenTel
		"195.165.0.1",
		// Belarus Beltelecom
		"217.21.32.1",
		// Moldova Moldtelecom
		"80.96.25.1",
		// Serbia Telekom
		"213.240.132.1",
		// Croatia HT
		"195.29.0.2",
		// Bosnia BH Telecom
		"195.222.112.1",
		// Slovenia Telekom
		"213.229.249.34",
		// Romania RDS
		"89.41.8.1",
		// Bulgaria Vivacom
		"194.153.145.1",
		// Greece OTE
		"195.170.1.1",
		// Albania Albtelekom
		"194.245.116.1",
		// Macedonia MakTel
		"195.26.96.1",
		// Montenegro Crnogorski Telekom
		"195.178.8.1",
		// Kosovo IPKO
		"77.74.80.1",
		// Lithuania Lietuvos Telekomas
		"212.59.1.5",
		// Hungary Magyar Telekom
		"195.228.252.1",
		// Czech Telefonica
		"62.24.97.1",
		// Slovakia Slovak Telekom
		"80.94.96.1",
		// Poland TPSA
		"194.204.152.34",
		// Poland Netia
		"217.17.45.53",
		// Austria A1 Telekom
		"194.24.130.1",
		// Portugal PT
		"194.79.1.1",
		// Ireland Eircom
		"193.120.192.66",
		// Luxembourg POST
		"194.154.1.2",
		// Iceland Siminn
		"194.105.232.1",
		// New Zealand Telecom
		"203.97.36.2",
		// New Zealand Vodafone
		"202.27.158.41",
		// Australia Telstra
		"139.130.4.5",
		// Australia Optus
		"211.29.132.12",
		// Australia TPG
		"203.12.160.35",
		// Malaysia TMNet
		"202.188.0.133", "202.188.1.5",
		// Indonesia Telkom
		"203.130.196.155",
		// Philippines PLDT
		"203.177.31.11",
		// Vietnam VNPT
		"203.162.4.191",
		// Thailand TOT
		"203.148.16.253",
		// Myanmar MPT
		"203.81.128.50",
		// Sri Lanka SLT
		"202.124.167.145",
		// Bangladesh BTCL
		"202.134.0.155",
		// Nepal Nepal Telecom
		"202.79.32.10",
		// Pakistan PTCL
		"209.150.154.1",
		// Saudi Aramco
		"165.228.151.1",
		// Kuwait Ministry of Communications
		"212.150.165.1",
		// Qatar Ooredoo
		"195.229.241.222",
		// Bahrain Batelco
		"213.39.64.1",
		// Oman TelecomOman
		"212.122.128.1",
		// Jordan Orange
		"212.77.198.28",
		// Lebanon Ogero
		"212.29.128.1",
		// Egypt TE
		"213.131.0.1",
		// Nigeria MTN
		"41.216.192.1",
		// Ghana Vodafone
		"196.46.224.1",
		// Ethiopia Ethio Telecom
		"196.188.120.4",
		// Tanzania TTCL
		"196.192.192.1",
		// Uganda MTN
		"41.210.64.1",
		// Cameroon Camtel
		"195.24.205.65",
		// Senegal Sonatel
		"213.210.1.66",
		// Tunisia Tunisie Telecom
		"197.1.40.1",
		// Morocco Maroc Telecom
		"196.200.25.1",
		// Algeria Algerie Telecom
		"193.191.172.1",
		// Libya LTT
		"212.25.14.1",
	}
}
