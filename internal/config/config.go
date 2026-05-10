package config

// 이 패키지는 사용자 홈 디렉터리의 JSON 설정 파일을 읽고 씁니다.

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// configFileName은 홈 디렉터리 아래에 둘 설정 파일의 basename입니다.
const configFileName = ".gatorconfig.json"

// Config는 디스크의 JSON 구조와 대응합니다. json 태그는 파일의 키 이름과 일치해야 합니다.
type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

// SetUser는 current_user_name을 바꾼 뒤, 전체 Config를 설정 파일에 다시 저장합니다.
func (cfg *Config) SetUser(userName string) error {
	cfg.CurrentUserName = userName
	return write(*cfg)
}

// Read는 홈 디렉터리의 설정 파일을 읽어 Config 값으로 반환합니다.
func Read() (Config, error) {
	fullPath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	cfg := Config{}
	err = decoder.Decode(&cfg)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// getConfigFilePath는 $HOME과 configFileName을 이어 절대 경로를 만듭니다.
func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(home, configFileName)
	return fullPath, nil
}

// write는 주어진 Config 전체를 설정 파일에 JSON으로 덮어씁니다.
func write(cfg Config) error {
	fullPath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(cfg)
	if err != nil {
		return err
	}

	return nil
}
