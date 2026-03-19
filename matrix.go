package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Terminal Colors
const (
	Reset      = "\033[0m"
	Green      = "\033[32m"
	LightGreen = "\033[92m"
	Cyan       = "\033[36m"
	Red        = "\033[31m"
	Yellow     = "\033[33m"
	Gray       = "\033[90m"
	Bold       = "\033[1m"
	Magenta    = "\033[35m"
	Blue       = "\033[34m"
	Blink      = "\033[5m"
)

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

// --- ORIGINAL BASE EFFECTS ---
func bootSequence() {
	logs := []string{
		"Loading kernel modules...",
		"Mounting virtual file systems...",
		"Starting cryptographic subsystems...",
		"Initializing neural network interfaces...",
		"Bypassing standard security protocols...",
		"Loading exploit payloads into RAM...",
	}
	for _, log := range logs {
		fmt.Printf("%s[  OK  ]%s %s\n", Green, Reset, log)
		time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
	}
}

func spinnerWait(msg string, seconds int) {
	spinner := []string{"|", "/", "-", "\\"}
	start := time.Now()
	i := 0
	for time.Since(start) < time.Duration(seconds)*time.Second {
		fmt.Printf("\r%s%s %s...%s", Yellow, spinner[i%len(spinner)], msg, Reset)
		time.Sleep(100 * time.Millisecond)
		i++
	}
	fmt.Printf("\r%s[DONE] %s...%s\n", Green, msg, Reset)
}

func systemCheck() {
	items := []string{"CPU Core Threads", "Memory Allocation", "Network Interfaces", "Proxy Chains"}
	for _, item := range items {
		fmt.Printf("%sChecking %-20s : %s", Gray, item, Reset)
		time.Sleep(150 * time.Millisecond)
		fmt.Printf("%sPASSED%s\n", Green, Reset)
	}
}

func ipSpoofing() {
	for i := 0; i < 15; i++ {
		fmt.Printf("\r%s[ROUTING]%s Hop Point -> %s%d.%d.%d.%d%s", Magenta, Reset, Cyan, rand.Intn(255), rand.Intn(255), rand.Intn(255), rand.Intn(255), Reset)
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Printf("\r%s[SECURE]%s IP Masked: %s127.0.0.1%s          \n", Green, Reset, Bold, Reset)
}

func hexDump() {
	for i := 0; i < 5; i++ {
		fmt.Printf("%s0x%08X%s  ", Cyan, rand.Int63n(0xFFFFFFFF), Reset)
		for j := 0; j < 8; j++ {
			fmt.Printf("%s%02X %s", Gray, rand.Intn(256), Reset)
		}
		fmt.Println()
		time.Sleep(50 * time.Millisecond)
	}
}

func matrixRain(seconds int) {
	chars := "0123456789ABCDEFHIJKLMNOPQRSTUVWXYZ$#@&%*+=-"
	start := time.Now()
	for time.Since(start) < time.Duration(seconds)*time.Second {
		line := make([]byte, 60)
		for i := range line {
			if rand.Intn(10) > 7 {
				line[i] = chars[rand.Intn(len(chars))]
			} else {
				line[i] = ' '
			}
		}
		fmt.Printf("%s%s%s\n", Green, string(line), Reset)
		time.Sleep(40 * time.Millisecond)
	}
}

func progressBar(label string, duration time.Duration) {
	for i := 0; i <= 20; i++ {
		fmt.Printf("\r%s%s %-20s %s[%s%s]%s %d%%", Bold, Cyan, label, Gray, Green, strings.Repeat("█", i)+strings.Repeat(" ", 20-i), Gray, i*5)
		time.Sleep(duration / 20)
	}
	fmt.Printf(" %s[OK]%s\n", Green, Reset)
}

// --- BATCH 1: ORIGINAL 30 EFFECTS (TRANSLATED) ---

func effectCrypto() {
	for i := 0; i < 5; i++ {
		fmt.Printf("%s[MINER]%s Hashrate: %d.%d TH/s | Nonce: %08x | Block: %d\n", Yellow, Reset, rand.Intn(100)+50, rand.Intn(99), rand.Int31(), rand.Intn(800000)+700000)
		time.Sleep(80 * time.Millisecond)
	}
}

func effectDNA() {
	bases := []string{"A", "T", "C", "G"}
	for i := 0; i < 6; i++ {
		seq := ""
		for j := 0; j < 20; j++ {
			seq += bases[rand.Intn(4)]
		}
		fmt.Printf("%s[DNA-SEQ]%s %s -> MATCH: %d%%\n", Magenta, Reset, seq, rand.Intn(20)+80)
		time.Sleep(60 * time.Millisecond)
	}
}

func effectCCTV() {
	fmt.Printf("%s[CCTV]%s Infiltrating Cameras...\n", Bold, Reset)
	cams := []string{"LOBBY", "SERVER_ROOM", "GARAGE", "ROOF"}
	for _, cam := range cams {
		fmt.Printf("  -> %s / %sNO SIGNAL%s -> %sONLINE%s\n", cam, Gray, Reset, Green, Reset)
		time.Sleep(100 * time.Millisecond)
	}
}

func effectBiometric() {
	fmt.Printf("%s[SCAN]%s Verifying Fingerprint...\n", Blue, Reset)
	for i := 0; i < 4; i++ {
		fmt.Printf("%s  @@@@@@\n  @@  @@\n  @@@@@@%s\n", Cyan, Reset)
		time.Sleep(100 * time.Millisecond)
		clearScreen()
	}
	fmt.Printf("%s[SCAN]%s Biometric Lock Bypassed.\n", Green, Reset)
}

func effectQuantum() {
	for i := 0; i < 8; i++ {
		fmt.Printf("\r%s[Q-BIT]%s Decryption State: |%d> + |%d> (Superposition)", Cyan, Reset, rand.Intn(2), rand.Intn(2))
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Println()
}

func effectSQL() {
	fmt.Printf("%s[SQLi]%s Extracting Database Tables...\n", Red, Reset)
	queries := []string{"SELECT * FROM users", "DROP TABLE logs", "UNION SELECT password, hash FROM admin"}
	for _, q := range queries {
		fmt.Printf("%s> Executing: %s%s\n", Gray, q, Reset)
		time.Sleep(150 * time.Millisecond)
	}
}

func effectRadar() {
	for i := 0; i < 5; i++ {
		fmt.Printf("\r%s[RADAR]%s Sweep: %s%s", Green, Reset, strings.Repeat(".", i), strings.Repeat(" ", 5-i))
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("\r%s[RADAR]%s 3 Targets Detected.        \n", Red, Reset)
}

func effectBank() {
	for i := 0; i < 4; i++ {
		fmt.Printf("%s[FUNDS]%s Routing: $%d,000 -> Offshore Account %04d\n", LightGreen, Reset, rand.Intn(900)+100, rand.Intn(9999))
		time.Sleep(120 * time.Millisecond)
	}
}

func effectCPU() {
	temp := 40
	for i := 0; i < 6; i++ {
		temp += rand.Intn(15)
		color := Yellow
		if temp > 80 {
			color = Red
		}
		fmt.Printf("\r%s[OVERRIDE]%s Core Temp: %s%d°C%s", Red, Reset, color, temp, Reset)
		time.Sleep(80 * time.Millisecond)
	}
	fmt.Println()
}

func effectSatellite() {
	fmt.Printf("%s[SAT]%s Establishing Uplink:\n", Blue, Reset)
	fmt.Printf("%s   \\   /   \n    \\ /    \n   ( O )   \n  /  |  \\  %s\n", Cyan, Reset)
	time.Sleep(300 * time.Millisecond)
}

func effectSMS() {
	fmt.Printf("%s[INTERCEPT]%s Decoding GSM Packets...\n", Magenta, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("  -> %s+1-555-0192: %s\"Meeting at 15:00.\"\n", Gray, Reset)
	fmt.Printf("  -> %s+44-770-112: %s\"Password: %06d\"\n", Gray, Reset, rand.Intn(999999))
}

func effectNetworkMap() {
	fmt.Printf("%s[NMAP]%s Mapping Topology:\n", Cyan, Reset)
	fmt.Printf("  [Router] -- [Firewall] -- %s[Target_DB]%s\n", Red, Reset)
	time.Sleep(200 * time.Millisecond)
}

func effectEMP() {
	fmt.Printf("\r%s[EMP]%s Charging Capacitors: ", Red, Reset)
	for i := 0; i < 5; i++ {
		fmt.Printf("%s%d%% ", Yellow, (i+1)*20)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()
}

func effectRansomware() {
	files := []string{"system32.dll", "config.json", "passwords.txt", "backup.zip"}
	for _, f := range files {
		fmt.Printf("%s[ENCRYPT]%s %s -> %s.LOCKED%s\n", Red, Reset, f, f, Reset)
		time.Sleep(80 * time.Millisecond)
	}
}

func effectDrone() {
	fmt.Printf("%s[DRONE]%s Swarm Link Active. 4 Units Deployed.\n", Blue, Reset)
	time.Sleep(200 * time.Millisecond)
}

func effectTraffic() {
	fmt.Printf("%s[CITY-CTL]%s Intersection 4A: ", Yellow, Reset)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("%sRED%s -> %sGREEN%s\n", Red, Reset, Green, Reset)
}

func effectScrape() {
	for i := 0; i < 4; i++ {
		fmt.Printf("%s[SCRAPE]%s Found Profile ID: %X | Email: hidden%d@mail.com\n", Cyan, Reset, rand.Int63(), rand.Intn(999))
		time.Sleep(50 * time.Millisecond)
	}
}

func effectSonar() {
	fmt.Printf("%s[SONAR]%s Sending Ping...\n", Blue, Reset)
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("%s[SONAR]%s Echo Received. Distance: %dm\n", Green, Reset, rand.Intn(5000)+1000)
}

func effectLaunchCodes() {
	fmt.Printf("\r%s[AUTH]%s Silo Access Codes: ", Red, Reset)
	for i := 0; i < 4; i++ {
		fmt.Printf("%04X-", rand.Intn(0xFFFF))
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("%sACCEPTED%s\n", Green, Reset)
}

func effectRFID() {
	fmt.Printf("%s[RFID]%s Copying Frequency: %s13.56 MHz%s\n", Magenta, Reset, Cyan, Reset)
	time.Sleep(200 * time.Millisecond)
}

func effectVoice() {
	fmt.Printf("%s[VOICE]%s Matching Waveform:\n", Blue, Reset)
	fmt.Printf("%s  ▂ ▃ ▅ ▆ ▇ █ ▇ ▆ ▅ ▃ ▂ %s %sMATCH%s\n", Cyan, Reset, Green, Reset)
	time.Sleep(200 * time.Millisecond)
}

func effectFacial() {
	fmt.Printf("%s[FACE]%s Geometry Analysis: 68 Points Matched.\n", Cyan, Reset)
	time.Sleep(150 * time.Millisecond)
}

func effect2FA() {
	fmt.Printf("%s[2FA]%s Generating OTP Token: ", Yellow, Reset)
	for i := 0; i < 10; i++ {
		fmt.Printf("\r%s[2FA]%s OTP: %06d", Yellow, Reset, rand.Intn(999999))
		time.Sleep(40 * time.Millisecond)
	}
	fmt.Println()
}

func effectErase() {
	fmt.Printf("%s[CLEAN]%s Deleting System Logs... %s/var/log/auth.log%s\n", Gray, Reset, Red, Reset)
	time.Sleep(250 * time.Millisecond)
}

func effectMalware() {
	fmt.Printf("%s[INJECT]%s Trojan.Win32.Dark.exe -> %sMEMORY%s\n", Red, Reset, Green, Reset)
	time.Sleep(100 * time.Millisecond)
}

func effectAlarms() {
	fmt.Printf("%s[ALARM]%s Building Security System: %sDISABLED%s\n", Yellow, Reset, Gray, Reset)
	time.Sleep(100 * time.Millisecond)
}

func effectCooling() {
	fmt.Printf("%s[HVAC]%s Server Room Cooling Fans: %sOFF%s\n", Cyan, Reset, Red, Reset)
	time.Sleep(100 * time.Millisecond)
}

func effectRadio() {
	fmt.Printf("%s[RADIO]%s Tuned to UHF Channel 4. Decryption Complete.\n", Blue, Reset)
	time.Sleep(150 * time.Millisecond)
}

func effectBotnet() {
	fmt.Printf("%s[BOTNET]%s %d Zombie Devices on Standby.\n", Magenta, Reset, rand.Intn(50000)+10000)
	time.Sleep(150 * time.Millisecond)
}

func effectReboot() {
	fmt.Printf("%s[SYS]%s Target Kernel Panic Triggered. Initiating Forced Reboot...\n", Bold+Red, Reset)
	time.Sleep(300 * time.Millisecond)
}

// --- BATCH 2: NEW 30 EFFECTS (ENGLISH ONLY) ---

func effectWifiCrack() {
	fmt.Printf("%s[WIFI]%s Scanning for WPA3 Handshakes...\n", Cyan, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[WIFI]%s Captured. Cracking Hash: %sadmin123%s\n", Green, Reset, Bold, Reset)
}

func effectKeylogger() {
	fmt.Printf("%s[KEYLOG]%s Intercepting Keystrokes: ", Magenta, Reset)
	keys := []string{"[SHIFT]", "s", "e", "c", "r", "e", "t", "9", "9", "[ENTER]"}
	for _, k := range keys {
		fmt.Printf("%s%s", Gray, k)
		time.Sleep(60 * time.Millisecond)
	}
	fmt.Println(Reset)
}

func effectDeepfake() {
	fmt.Printf("%s[SYNTH]%s Generating Deepfake Audio Profile...\n", Blue, Reset)
	for i := 0; i < 3; i++ {
		fmt.Printf("\r%s[SYNTH]%s Voice modulation at %d%%", Blue, Reset, (i+1)*33)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("\n%s[SYNTH]%s Target voice successfully cloned.\n", Green, Reset)
}

func effectLaserGrid() {
	fmt.Printf("%s[LASER]%s Disabling Physical Security Grid...\n", Yellow, Reset)
	for i := 0; i < 3; i++ {
		fmt.Printf("%s  - - - - -%s\n", Red, Reset)
		time.Sleep(80 * time.Millisecond)
	}
	fmt.Printf("%s  - - - - -%s (OFFLINE)\n", Green, Reset)
}

func effectPhishing() {
	fmt.Printf("%s[PHISH]%s Deploying Spear-Phishing Campaign to C-Suite...\n", Red, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[PHISH]%s 1 Target Compromised. Credentials Acquired.\n", Green, Reset)
}

func effectDarkWeb() {
	fmt.Printf("%s[ONION]%s Routing Traffic Through Dark Web Relays:\n", Gray, Reset)
	relays := []string{"Berlin", "Moscow", "Tokyo", "Unknown"}
	for _, r := range relays {
		fmt.Printf("  -> Node: %s\n", r)
		time.Sleep(80 * time.Millisecond)
	}
}

func effectZeroDay() {
	fmt.Printf("%s[0-DAY]%s Compiling custom exploit payload...\n", Bold+Magenta, Reset)
	time.Sleep(250 * time.Millisecond)
	fmt.Printf("%s[0-DAY]%s Injection successful. Root privileges escalated.\n", Green, Reset)
}

func effectStuxnet() {
	fmt.Printf("%s[SCADA]%s Interfacing with Industrial Centrifuges...\n", Yellow, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[SCADA]%s Rotor speeds increased by 400%%. Imminent Failure.\n", Red, Reset)
}

func effectMainframe() {
	fmt.Printf("%s[MAINFRAME]%s Bypassing Hypervisor Security Rings...\n", Cyan, Reset)
	for i := 5; i > 0; i-- {
		fmt.Printf("\r%s[MAINFRAME]%s Ring %d Breached.", Cyan, Reset, i)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()
}

func effectCryptoWallet() {
	fmt.Printf("%s[WALLET]%s Accessing Hardware Wallet Keystore...\n", Magenta, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[WALLET]%s 12.4 BTC Transferred to Tumbler.\n", LightGreen, Reset)
}

func effectSocialEng() {
	fmt.Printf("%s[SOC-ENG]%s Initiating automated AI support call to target...\n", Blue, Reset)
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("%s[SOC-ENG]%s Target verified identity. SMS token intercepted.\n", Green, Reset)
}

func effectGridShutdown() {
	fmt.Printf("%s[POWER]%s Accessing Regional Power Grid Controller...\n", Red, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[POWER]%s Sector 7G Substation: %sOFFLINE%s\n", Red, Reset, Bold+Red, Reset)
}

func effectGPS() {
	fmt.Printf("%s[GPS-SPOOF]%s Altering target's navigation coordinates...\n", Yellow, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[GPS-SPOOF]%s Destination rerouted to 34°03'08.2\"N 118°14'37.3\"W\n", Green, Reset)
}

func effectBluetooth() {
	fmt.Printf("%s[BLUETOOTH]%s Bluesnarfing nearby mobile devices...\n", Cyan, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[BLUETOOTH]%s Downloaded 45 Contacts & 12 Messages.\n", Green, Reset)
}

func effectSteganography() {
	fmt.Printf("%s[STEGO]%s Extracting hidden data from image payload...\n", Magenta, Reset)
	time.Sleep(250 * time.Millisecond)
	fmt.Printf("%s[STEGO]%s Hidden blueprint.pdf recovered.\n", LightGreen, Reset)
}

func effectNeuralLink() {
	fmt.Printf("%s[BCI]%s Attempting connection to Neural Implant...\n", Bold+Blue, Reset)
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("%s[BCI]%s Cortical read access granted. Writing false memories...\n", Red, Reset)
}

func effectFirewall() {
	fmt.Printf("%s[FIREWALL]%s Evading Deep Packet Inspection (DPI)...\n", Yellow, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[FIREWALL]%s Payload disguised as standard HTTPS traffic.\n", Green, Reset)
}

func effectAirTraffic() {
	fmt.Printf("%s[ATC]%s Intercepting Air Traffic Control communications...\n", Cyan, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("  -> Flight 815: %s\"Hold position at FL350.\"%s\n", Gray, Reset)
}

func effectSubmarine() {
	fmt.Printf("%s[CABLE]%s Tapping into Trans-Atlantic Fiber Optic Cable...\n", Blue, Reset)
	for i := 0; i < 4; i++ {
		fmt.Printf("\r%s[CABLE]%s Siphoning Data: %d TB/s", Blue, Reset, rand.Intn(10)+5)
		time.Sleep(80 * time.Millisecond)
	}
	fmt.Println()
}

func effectStockMarket() {
	fmt.Printf("%s[HFT]%s Manipulating High-Frequency Trading Algorithms...\n", LightGreen, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[HFT]%s Shorting target stock. Profit margin: +$4.2M\n", Green, Reset)
}

func effectSelfDestruct() {
	fmt.Printf("%s[CRITICAL]%s Overriding physical safety limiters on target hardware...\n", Bold+Red, Reset)
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("%s[CRITICAL]%s Self-destruct sequence armed.\n", Blink+Red, Reset)
}

func effectOrbitalStrike() {
	fmt.Printf("%s[ORBITAL]%s Calculating kinetic bombardment trajectories...\n", Gray, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[ORBITAL]%s Target locked. Awaiting launch authorization.\n", Yellow, Reset)
}

func effectMemoryDump() {
	fmt.Printf("%s[MEM-DUMP]%s Reading live kernel memory...\n", Cyan, Reset)
	for i := 0; i < 3; i++ {
		fmt.Printf("%s[0x%016X] %08X %08X %08X%s\n", Gray, rand.Int63(), rand.Int31(), rand.Int31(), rand.Int31(), Reset)
		time.Sleep(60 * time.Millisecond)
	}
}

func effectPacketSniffer() {
	fmt.Printf("%s[SNIFF]%s Capturing TCP/UDP packets on eth0...\n", Magenta, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[SNIFF]%s 1,024 packets captured. Parsing for plaintext passwords.\n", Green, Reset)
}

func effectBotnetDDoS() {
	fmt.Printf("%s[DDOS]%s Directing Botnet swarm to target IP...\n", Red, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[DDOS]%s Sending 45.6 Tbps of garbage traffic. Target is DOWN.\n", Bold+Red, Reset)
}

func effectVLAN() {
	fmt.Printf("%s[VLAN]%s Hopping virtual networks...\n", Blue, Reset)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("%s[VLAN]%s Escaped Guest VLAN. Now on Admin Subnet.\n", Green, Reset)
}

func effectMicrophone() {
	fmt.Printf("%s[MIC]%s Activating ambient listening on target device...\n", Cyan, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[MIC]%s Recording audio. Voice levels detected.\n", LightGreen, Reset)
}

func effectThermalImaging() {
	fmt.Printf("%s[THERMAL]%s Scanning building for heat signatures...\n", Red, Reset)
	time.Sleep(150 * time.Millisecond)
	fmt.Printf("%s[THERMAL]%s 4 lifeforms detected in Server Room B.\n", Yellow, Reset)
}

func effectPassHash() {
	fmt.Printf("%s[CRACK]%s Brute-forcing NTLM hashes...\n", Magenta, Reset)
	for i := 0; i < 5; i++ {
		fmt.Printf("\r%s[CRACK]%s Trying combination %d...", Magenta, Reset, rand.Intn(999999))
		time.Sleep(40 * time.Millisecond)
	}
	fmt.Printf("\n%s[CRACK]%s Hash cracked: admin_password123\n", Green, Reset)
}

func effectDataExfil() {
	fmt.Printf("%s[EXFIL]%s Exfiltrating highly classified documents...\n", Blue, Reset)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("%s[EXFIL]%s 4.2 Terabytes successfully transferred to secure drop.\n", Green, Reset)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	clearScreen()

	// ASCII Logo
	fmt.Printf("%s%s", Green, Bold)
	fmt.Println(`
	███╗   ███╗ █████╗ ████████╗██████╗ ██╗██╗  ██╗
	████╗ ████║██╔══██╗╚══██╔══╝██╔══██╗██║╚██╗██╔╝
	██╔████╔██║███████║   ██║   ██████╔╝██║ ╚███╔╝
	██║╚██╔╝██║██╔══██║   ██║   ██╔══██╗██║ ██╔██╗
	██║ ╚═╝ ██║██║  ██║   ██║   ██║  ██║██║██╔╝ ██╗
	╚═╝     ╚═╝╚═╝  ╚═╝   ╚═╝   ╚═╝  ╚═╝╚═╝╚═╝  ╚═╝`)
	fmt.Printf("\n%s    >> GLOBAL OMNI-HACK OPERATING SYSTEM <<\n\n", Reset)
	time.Sleep(500 * time.Millisecond)

	// Core boot
	bootSequence()
	systemCheck()
	ipSpoofing()

	// Batch 1 (Original 30)
	fmt.Println(Bold + Cyan + "\n--- EXTENDED ATTACK AND ANALYSIS PROTOCOLS ---" + Reset)
	effectCrypto()
	effectDNA()
	effectCCTV()
	effectBiometric()
	effectQuantum()
	effectSQL()
	effectRadar()
	effectBank()
	effectCPU()
	effectSatellite()
	effectSMS()
	effectNetworkMap()
	effectEMP()
	effectRansomware()
	effectDrone()
	effectTraffic()
	effectScrape()
	effectSonar()
	effectLaunchCodes()
	effectRFID()
	effectVoice()
	effectFacial()
	effect2FA()
	effectMalware()
	effectAlarms()
	effectCooling()
	effectRadio()
	effectBotnet()
	effectErase()
	effectReboot()

	// Batch 2 (New 30)
	fmt.Println(Bold + Magenta + "\n--- ADVANCED BLACK-OPS SUBROUTINES ---" + Reset)
	effectWifiCrack()
	effectKeylogger()
	effectDeepfake()
	effectLaserGrid()
	effectPhishing()
	effectDarkWeb()
	effectZeroDay()
	effectStuxnet()
	effectMainframe()
	effectCryptoWallet()
	effectSocialEng()
	effectGridShutdown()
	effectGPS()
	effectBluetooth()
	effectSteganography()
	effectNeuralLink()
	effectFirewall()
	effectAirTraffic()
	effectSubmarine()
	effectStockMarket()
	effectSelfDestruct()
	effectOrbitalStrike()
	effectMemoryDump()
	effectPacketSniffer()
	effectBotnetDDoS()
	effectVLAN()
	effectMicrophone()
	effectThermalImaging()
	effectPassHash()
	effectDataExfil()

	fmt.Println()
	spinnerWait("Analyzing final security layers", 2)
	hexDump()

	fmt.Println(Bold + "[*] Raw Data Stream (Matrix Mode Active):" + Reset)
	matrixRain(2)

	fmt.Println()
	progressBar("System_Infiltration", 800*time.Millisecond)
	progressBar("Rootkit_Installation", 600*time.Millisecond)
	progressBar("Clearing_Tracks", 1000*time.Millisecond)

	// FINAL
	fmt.Printf("\n%s%s%s >> OMNI-ACCESS GRANTED << %s\n", Bold, Green, Blink, Reset)
	fmt.Println(Gray + "Access granted to all global systems." + Reset)

	fmt.Print("\n" + Bold + Red + "root@omni-core:~# " + Reset)
	var pause string
	fmt.Scanln(&pause)
}
