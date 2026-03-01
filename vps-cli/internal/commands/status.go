package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/system"
	"github.com/dungnt/vps-cli/internal/utils"
)

var (
	statusServices bool
	statusPorts    bool
	statusSecurity bool
	statusFull     bool
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show system status and health",
	Run:   runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)

	statusCmd.Flags().BoolVar(&statusServices, "services", false, "Show service status")
	statusCmd.Flags().BoolVar(&statusPorts, "ports", false, "Show listening ports")
	statusCmd.Flags().BoolVar(&statusSecurity, "security", false, "Show security status")
	statusCmd.Flags().BoolVar(&statusFull, "full", false, "Show all information")
}

func runStatus(cmd *cobra.Command, args []string) {
	showAll := statusFull || (!statusServices && !statusPorts && !statusSecurity)

	if showAll || (!statusServices && !statusPorts && !statusSecurity) {
		printSystemOverview()
	}

	if showAll || statusServices {
		printServicesStatus()
	}

	if showAll || statusPorts {
		printPorts()
	}

	if showAll || statusSecurity {
		printSecurityStatus()
	}
}

func printSystemOverview() {
	info, err := system.GetSystemInfo()
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to get system info")
	}

	fmt.Println("\n=== System Overview ===")
	fmt.Printf("Hostname:  %s\n", info.Hostname)
	fmt.Printf("OS:        %s\n", info.OS)
	fmt.Printf("Kernel:    %s\n", info.Kernel)
	fmt.Printf("Uptime:    %s\n", info.Uptime)
	fmt.Printf("Timezone:  %s\n", info.Timezone)
	fmt.Printf("Load Avg:  %s\n", info.LoadAvg)

	fmt.Println("\n=== CPU ===")
	fmt.Printf("Model:     %s\n", info.CPU.Model)
	fmt.Printf("Cores:     %d\n", info.CPU.Cores)
	fmt.Printf("Usage:     %.1f%%\n", info.CPU.Usage)

	fmt.Println("\n=== Memory ===")
	fmt.Printf("Total:     %s\n", system.FormatBytes(info.Memory.Total*1024))
	fmt.Printf("Used:      %s (%.1f%%)\n", system.FormatBytes(info.Memory.Used*1024), info.Memory.UsagePct)
	fmt.Printf("Available: %s\n", system.FormatBytes(info.Memory.Available*1024))

	fmt.Println("\n=== Disk ===")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "MOUNT\tTOTAL\tUSED\tFREE\tUSAGE")
	for _, disk := range info.Disk {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%.1f%%\n",
			disk.Mount,
			system.FormatBytes(disk.Total*1024*1024),
			system.FormatBytes(disk.Used*1024*1024),
			system.FormatBytes(disk.Free*1024*1024),
			disk.UsagePct,
		)
	}
	w.Flush()
}

func printServicesStatus() {
	fmt.Println("\n=== Services ===")

	services, err := system.GetAllServicesStatus()
	if err != nil {
		fmt.Println("Failed to get service status")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SERVICE\tSTATUS\tENABLED")

	for _, svc := range services {
		status := svc.Status
		if svc.Status == "active" {
			status = "\033[32mactive\033[0m"
		} else if svc.Status == "inactive" {
			status = "\033[31minactive\033[0m"
		}

		enabled := "yes"
		if !svc.Enabled {
			enabled = "no"
		}

		fmt.Fprintf(w, "%s\t%s\t%s\n", svc.Name, status, enabled)
	}

	w.Flush()
}

func printPorts() {
	fmt.Println("\n=== Listening Ports ===")

	netInfo, err := system.GetNetworkInfo()
	if err != nil {
		fmt.Println("Failed to get network info")
		return
	}

	fmt.Printf("Public IP: %s\n\n", netInfo.PublicIP)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PROTO\tPORT\tSERVICE")

	for _, port := range netInfo.Ports {
		fmt.Fprintf(w, "%s\t%s\t%s\n", port.Protocol, port.Port, port.Service)
	}

	w.Flush()
}

func printSecurityStatus() {
	fmt.Println("\n=== Security ===")

	secInfo := system.GetSecurityInfo()

	firewallStatus := secInfo.Firewall
	if secInfo.Firewall == "active" {
		firewallStatus = "\033[32m" + secInfo.Firewall + "\033[0m"
	} else {
		firewallStatus = "\033[31m" + secInfo.Firewall + "\033[0m"
	}

	fail2banStatus := secInfo.Fail2ban
	if secInfo.Fail2ban == "active" {
		fail2banStatus = "\033[32m" + secInfo.Fail2ban + "\033[0m"
	} else {
		fail2banStatus = "\033[31m" + secInfo.Fail2ban + "\033[0m"
	}

	fmt.Printf("Firewall (UFW):  %s\n", firewallStatus)
	fmt.Printf("Fail2ban:        %s\n", fail2banStatus)
	fmt.Printf("Pending Updates: %d\n", secInfo.PendingUpdates)
}
