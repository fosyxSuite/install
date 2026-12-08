package secrets

// Het sleutelbestand wordt nu veilig gelezen en atomair gepubliceerd, zodat gelijktijdige starts dezelfde sleutel gebruiken.
import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// loadFileMasterKey bepaalt de map via DATA_DIR en gebruikt bij een lege
// waarde os.UserConfigDir()/fosyxinstaller. Lees master.key eerst met
// readMasterKeyFile. Maak alleen bij os.ErrNotExist de map met modus 0700
// en publiceer een sleutelbestand. Lees daarna master.key opnieuw,
// zodat gelijktijdige starts de sleutel van dezelfde winnaar gebruiken.
// Geef errDataDir als de gegevensmap niet kan worden bepaald of gemaakt.
func loadFileMasterKey() ([masterKeySize]byte, error) {
	var zero [masterKeySize]byte
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		configDir, err := os.UserConfigDir()
		if err != nil {
			return zero, errDataDir
		}
		dir = filepath.Join(configDir, "fosyxinstaller")
	}

	path := filepath.Join(dir, masterKeyFile)
	key, err := readMasterKeyFile(path)
	if !errors.Is(err, os.ErrNotExist) {
		return key, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return zero, errDataDir
	}
	if err := publishMasterKeyFile(path); err != nil {
		return zero, err
	}
	key, err = readMasterKeyFile(path)
	if err != nil {
		return zero, errReadKeyFile
	}
	return key, nil
}

// readMasterKeyFile gebruikt os.Lstat om symlinks en andere niet-reguliere
// bestanden te weigeren. Controleer modus 0600 op Unix; op Windows gelden
// de toegangsrechten van de gegevensmap. Lees maximaal masterKeySize+1 bytes.
// Geef os.ErrNotExist alleen als het pad bij de eerste controle ontbreekt.
// Geef bij alle andere fouten de nulsleutel en errReadKeyFile.
func readMasterKeyFile(path string) ([masterKeySize]byte, error) {
	var key [masterKeySize]byte
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return key, os.ErrNotExist
	}
	if err != nil || !info.Mode().IsRegular() {
		return key, errReadKeyFile
	}

	file, err := os.Open(path)
	if err != nil {
		return key, errReadKeyFile
	}
	defer file.Close()

	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return key, errReadKeyFile
	}
	if runtime.GOOS != "windows" && opened.Mode().Perm() != 0o600 {
		return key, errReadKeyFile
	}
	data, err := io.ReadAll(io.LimitReader(file, masterKeySize+1))
	if err != nil || len(data) != masterKeySize {
		return key, errReadKeyFile
	}
	copy(key[:], data)
	return key, nil
}

// publishMasterKeyFile genereert 32 bytes via crypto/rand en schrijft ze
// naar een tijdelijk bestand in dezelfde map met modus 0600 op Unix.
// Synchroniseer en sluit dat bestand vóór publicatie via os.Link naar path.
// Ruim het tijdelijke bestand altijd op. Een al bestaand doel is succes,
// zodat de aanroeper de winnende sleutel kan lezen. Zet overige fouten
// om naar errCreateKeyFile zonder paden of sleutelbytes in de melding.
func publishMasterKeyFile(path string) error {
	var key [masterKeySize]byte
	if _, err := rand.Read(key[:]); err != nil {
		return errCreateKeyFile
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".master.key-*")
	if err != nil {
		return errCreateKeyFile
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if runtime.GOOS != "windows" {
		if err := file.Chmod(0o600); err != nil {
			return errCreateKeyFile
		}
	}
	if _, err := file.Write(key[:]); err != nil {
		return errCreateKeyFile
	}
	if err := file.Sync(); err != nil {
		return errCreateKeyFile
	}
	if err := file.Close(); err != nil {
		return errCreateKeyFile
	}
	if err := os.Link(file.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return errCreateKeyFile
	}
	return nil
}
