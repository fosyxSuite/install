package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// FakeCoreEnvFile is het bestand in DATA_DIR waar StorageCore op de nephost de omgeving schrijft.
const FakeCoreEnvFile = "fake-core.env"

// StorageCore is een Core die vóór StartCore de S3-gegevens uit Ceph haalt en
// aan Core meegeeft. Is Apply gezet (echte host), dan schrijft Apply de omgeving;
// anders komt hij in DataDir/fake-core.env (0600).
type StorageCore struct {
	Core
	Ceph     Ceph
	CephName string
	DataDir  string
	Apply    func(ctx context.Context, env string, secrets []string) error
}

// StorageEnv bouwt de omgevingsregels voor Core.
func StorageEnv(a S3Access) string {
	return fmt.Sprintf("STORAGE_BACKEND=s3\nS3_ENDPOINT=%s\nS3_BUCKET=%s\nS3_ACCESS_KEY=%s\nS3_SECRET_KEY=%s\n",
		a.Endpoint, a.Bucket, a.AccessKey, a.SecretKey)
}

func (s *StorageCore) StartCore(ctx context.Context, spec CoreSpec) error {
	a, err := s.Ceph.Access(ctx, s.CephName)
	if err != nil {
		return fmt.Errorf("opslag voor Core ophalen mislukt: %s", maskSecrets(err.Error(), a.Secrets()))
	}
	env := StorageEnv(a)
	if err := s.write(ctx, env, a.Secrets()); err != nil {
		return fmt.Errorf("opslagomgeving voor Core schrijven mislukt: %s", maskSecrets(err.Error(), a.Secrets()))
	}
	if err := s.Core.StartCore(ctx, spec); err != nil {
		return fmt.Errorf("%s", maskSecrets(err.Error(), a.Secrets()))
	}
	return nil
}

func (s *StorageCore) write(ctx context.Context, env string, secrets []string) error {
	if s.Apply != nil {
		return s.Apply(ctx, env, secrets)
	}
	path := filepath.Join(s.DataDir, FakeCoreEnvFile)
	if err := os.MkdirAll(s.DataDir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(env), 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// ApplyCoreEnvLXC schrijft de omgeving naar /etc/fosyx/storage.env (0600) in de container.
func ApplyCoreEnvLXC(ctx context.Context, pm ProxmoxClient, vmid int, env string, secrets []string) error {
	return writeCoreFile(ctx, pm, vmid, "/etc/fosyx/storage.env", "0600", env, secrets)
}
