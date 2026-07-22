rsrc:
	rsrc.exe -manifest app.exe.manifest -ico app.ico -o rsrc.syso

build: rsrc
	go build -ldflags "-H windowsgui" -o app.exe .

run: build
	./app.exe