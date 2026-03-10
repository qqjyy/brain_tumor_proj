package service

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

func CallPythonAI(apiUrl string, filePath string) ([]byte, error) {
	bodyBuf := &bytes.Buffer{}
	bodyWriter := multipart.NewWriter(bodyBuf)

	// 构建表单文件
	fileWriter, err := bodyWriter.CreateFormFile("image", filePath)
	if err != nil {
		return nil, err
	}
	fh, _ := os.Open(filePath)
	defer fh.Close()
	io.Copy(fileWriter, fh)
	bodyWriter.Close()

	resp, err := http.Post(apiUrl, bodyWriter.FormDataContentType(), bodyBuf)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}