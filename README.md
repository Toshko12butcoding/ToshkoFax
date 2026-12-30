# Toshko Fax

An online fax machine for Windows. It opens in your web browser and sends real files.

## How to use it

1. Download `ToshkoFax.exe` from the file list above (or from **Releases**) and run it. Keep its black window open.
2. Your number is at the top. You get a new one every time you open the fax.
3. Add files or a folder (or drop them on the page), dial the other number and press **Call**.
4. The other side presses **Accept**. The files are saved in `Downloads\ToshkoFax`.

To send to yourself, open it twice.

## Good to know

- You need internet. Numbers are connected through the free PeerJS service.
- Only give your number to people you know. A program (.exe) from a stranger can harm your PC.
- Very big files (several GB) may not work.
- Empty folders are not sent.

## Secret numbers

Try `123` or '69',`420` and `67` . There are prank numbers too.

## Build it yourself

`GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ToshkoFax.exe .`
