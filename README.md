# Youtube to MP3

## Description

This tool's input is as following format:

```yaml
concurrent_jobs: 3
output_dir: output
list:
  - name: 開場
    url: https://youtu.be/2-ItSBbE-bs?si=VdqQ4xs24TB_yT7p
  - name: 第一幕
    url: https://youtu.be/7s8oB6wuANg?si=Db1uh_ongD8njyoi
  - name: 第二幕
    url: https://youtu.be/2-q_mDVZqKc?si=GwTlcxL9CvrVCSp1
  - name: 第三幕
    url: https://youtu.be/yFP77DXm8DQ?si=4FKhMXikYpuTHB3_
  - name: 第四幕-1
    url: https://youtu.be/jq4sMjUndBE?si=UkNGC2AhQmmfrtta
  - name: 第四幕-2
    url: https://youtu.be/yFP77DXm8DQ?si=4FKhMXikYpuTHB3_
  - name: 第五_六幕
    url: https://youtu.be/I8qDDBkMhQ0?si=NFl89vEH-lF4SM_Y
```

The program reads the `list`, and converts every item's url's youtube video's soundtrack to mp3 file, which is named as item's name. For example, the first item will be converted to "開場.mp3", the second item will be converted to "第一幕.mp3", and so on. The output directory will be created as `output_dir` if not exists; if the directory exist, it will report error and abort.

The program will use as many goroutine as possible to download and convert the videos in parallel. 

## Usage

```bash
go run main.go
```
