package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/eevandeya/lar/internal/api"
	"github.com/eevandeya/lar/internal/config"
)

func (s *Server) getMachineOrWriteError(w http.ResponseWriter, query url.Values) (*config.Machine, error) {
	machineName := query.Get("machine")

	if machineName == "" {
		if err := writeError(w, http.StatusBadRequest, api.MissingMachineName, "missing machine name query param"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return nil, errors.New("machine name query is missing in query")
	}

	machine, ok := s.cfg.Machines[machineName]
	if !ok {
		if err := writeError(w, http.StatusBadRequest, api.InvalidMachineName, "invalid machine name"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return nil, errors.New("no much for requested machine in config")
	}

	return machine, nil
}

func (s *Server) statusHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	machine, err := s.getMachineOrWriteError(w, query)
	if err != nil {
		return
	}

	if !machine.Capabilities.Status {
		writeError(w, http.StatusConflict,
			api.StatusNotConfigured,
			fmt.Sprintf("status capability is not configured for machine '%s'", machine.Name))
		return
	}

	ifi, err := s.deps.InterfaceByName(*s.cfg.Server.ARPInterfaceName)
	if err != nil {
		if err = writeError(w, http.StatusInternalServerError, api.InterfaceUnavailable, "configured interface is unavailable"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return
	}

	online, err := s.deps.ArpProbe(machine.MAC, machine.Address, ifi)
	if err != nil {
		slog.Error("ARP probe failed", "err", err)
		if err = writeError(w, http.StatusInternalServerError, api.ARPProbingFailed, "arp probing has failed"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return
	}

	response := api.StatusResponse{Online: online}

	w.Header().Set("Content-Type", api.ApplicationJSON)
	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		slog.Error("failed to write error response", "err", err)
		return
	}

}

func (s *Server) wakeHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	machine, err := s.getMachineOrWriteError(w, query)
	if err != nil {
		return
	}

	if !machine.Capabilities.Wake {
		writeError(w, http.StatusConflict,
			api.WakeNotConfigured,
			fmt.Sprintf("wake capability is not configured for machine '%s'", machine.Name))
		return
	}

	err = s.deps.Wake(machine.MAC, s.cfg.Server.Broadcast)
	if err != nil {
		slog.Error("Wake-on-Lan failed", "err", err)
		if err = writeError(w, http.StatusInternalServerError, api.WOLFailed, "wake-on-lan failed"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) shutdownHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	machine, err := s.getMachineOrWriteError(w, query)
	if err != nil {
		return
	}

	if !machine.Capabilities.Shutdown {
		writeError(w, http.StatusConflict,
			api.ShutdownNotConfigured,
			fmt.Sprintf("shutdown capability is not configured for machine '%s'", machine.Name))
		return
	}

	err = s.deps.Shutdown(ShutdownConfig{
		IP:      machine.Address,
		SSHPort: machine.SSHConfig.Port,
		KeyPath: machine.SSHConfig.IdentityFilePath,
		User:    machine.SSHConfig.User,
		OS:      machine.SSHConfig.OS})

	if err != nil {
		slog.Debug("failed to shutdown machine", "err", err)
		if err = writeError(w, http.StatusInternalServerError, api.SSHFailed, "ssh to machine failed"); err != nil {
			slog.Error("failed to write error response", "err", err)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}
