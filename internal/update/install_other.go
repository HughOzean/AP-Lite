//go:build !darwin && !windows

package update

import "errors"

func installation(string) (string, error)      { return "", errors.New("unsupported update platform") }
func workParent(path string) string            { return path }
func waitForExit(int) error                    { return errors.New("unsupported update platform") }
func replaceInstallation(string, string) error { return errors.New("unsupported update platform") }
func relaunch(string) error                    { return errors.New("unsupported update platform") }
