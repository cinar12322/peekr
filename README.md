# peekr

Terminal açılınca her şeyi tek bakışta gösteren Go TUI dashboard.

![Alt](https://repobeats.axiom.co/api/embed/875458782759bc52cd56d73a3818a97cd66a2ded.svg "Repobeats analytics image")

[![Version](https://img.shields.io/github/v/release/cinar12322/peekr)](https://github.com/cinar12322/peekr)
![Build](https://img.shields.io/github/actions/workflow/status/cinar12322/peekr/ci.yml)
![Issues](https://img.shields.io/github/issues/cinar12322/peekr)
![PR](https://img.shields.io/github/issues-pr/cinar12322/peekr)
![Last Commit](https://img.shields.io/github/last-commit/cinar12322/peekr)
![Repo Size](https://img.shields.io/github/repo-size/cinar12322/peekr)
![Contributors](https://img.shields.io/github/contributors/cinar12322/peekr)
![Forks](https://img.shields.io/github/forks/cinar12322/peekr)
![Watchers](https://img.shields.io/github/watchers/cinar12322/peekr)
![Code Size](https://img.shields.io/github/languages/code-size/cinar12322/peekr)
![Top Language](https://img.shields.io/github/languages/top/cinar12322/peekr)
![Go Version](https://img.shields.io/github/go-mod/go-version/cinar12322/peekr)
![License](https://img.shields.io/github/license/cinar12322/peekr)
![Stars](https://img.shields.io/github/stars/cinar12322/peekr)

---

**peekr**, sistem sağlığınızı, ağ durumunuzu, Docker container'larınızı ve Ollama modellerinizi tek bir ekrandan takip etmenizi sağlayan, Go ile yazılmış yüksek performanslı bir TUI dashboard'dur.

## Özellikler

- **Sistem Metrikleri**: CPU kullanımı, sıcaklık, RAM/Swap ve GPU (NVIDIA) takibi.
- **Ağ Durumu**: Aktif interface, IP, Ping ve canlı indirme/yükleme hızı.
- **Docker**: Container listesi, çalışma süreleri ve port bilgileri.
- **Ollama**: Yüklü modeller ve hangilerinin aktif olduğu.
- **Görev Yönetimi**: TUI üzerinden dinamik görev ekleme ve tamamlama.

## Kurulum

```bash
go build -o peekr
./peekr
```

## Kullanım

| Tuş | Eylem |
|-----|--------|
| `t` | Yeni görev ekle |
| `T` / `x` | Seçili görevi tamamla |
| `↑` / `↓` veya `j` / `k` | Görev listesinde gezin |
| `q` | Çıkış |

## Yapılandırma

`config.yaml` dosyasını düzenleyerek widget'ları açıp kapatabilir ve tema değiştirebilirsiniz (Dracula/Catppuccin).

---
*Created by [cinar12322](https://github.com/cinar12322)*