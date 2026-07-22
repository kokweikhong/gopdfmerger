package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// PDFItem represents a row in our TableView
type PDFItem struct {
	Index    int
	FileName string
	FullPath string
}

// PDFTableModel handles data binding for TableView
type PDFTableModel struct {
	walk.TableModelBase
	items []*PDFItem
}

func (m *PDFTableModel) RowCount() int {
	return len(m.items)
}

func (m *PDFTableModel) Value(row, col int) interface{} {
	item := m.items[row]
	switch col {
	case 0:
		return item.Index + 1
	case 1:
		return item.FileName
	case 2:
		return item.FullPath
	}
	return nil
}

func main() {
	var mainWindow *walk.MainWindow
	var tableView *walk.TableView
	model := &PDFTableModel{items: make([]*PDFItem, 0)}

	// Re-indexes items and refreshes UI
	refreshTable := func() {
		for i, item := range model.items {
			item.Index = i
		}
		model.PublishRowsReset()
	}

	// Extract full path slice for merging
	getFilePaths := func() []string {
		paths := make([]string, len(model.items))
		for i, item := range model.items {
			paths[i] = item.FullPath
		}
		return paths
	}

	MainWindow{
		AssignTo: &mainWindow,
		Title:    "PDF Merger Pro",
		MinSize:  Size{Width: 650, Height: 480},
		Size:     Size{Width: 700, Height: 520},
		Layout:   VBox{Margins: Margins{Left: 16, Top: 16, Right: 16, Bottom: 16}, Spacing: 12},
		Children: []Widget{
			// Header Label
			Label{
				Text: "Arrange PDF Merge Order",
				Font: Font{PointSize: 11, Bold: true},
			},

			// TableView declaration (Columns slice sets up the table structure automatically)
			TableView{
				AssignTo: &tableView,
				Model:    model,
				Columns: []TableViewColumn{
					{Title: "#", Width: 40},
					{Title: "File Name", Width: 200},
					{Title: "Full Path", Width: 400},
				},
			},

			// Control Bar (Action Buttons)
			Composite{
				Layout: HBox{MarginsZero: true, Spacing: 8},
				Children: []Widget{
					PushButton{
						Text: "Add Files...",
						OnClicked: func() {
							dlg := walk.FileDialog{
								Title:  "Select PDF Files",
								Filter: "PDF Files (*.pdf)|*.pdf",
							}
							if ok, err := dlg.ShowOpenMultiple(mainWindow); err == nil && ok {
								for _, path := range dlg.FilePaths {
									model.items = append(model.items, &PDFItem{
										FileName: filepath.Base(path),
										FullPath: path,
									})
								}
								refreshTable()
							}
						},
					},
					PushButton{
						Text: "Move Up",
						OnClicked: func() {
							idx := tableView.CurrentIndex()
							if idx > 0 {
								model.items[idx], model.items[idx-1] = model.items[idx-1], model.items[idx]
								refreshTable()
								tableView.SetCurrentIndex(idx - 1)
							}
						},
					},
					PushButton{
						Text: "Move Down",
						OnClicked: func() {
							idx := tableView.CurrentIndex()
							if idx >= 0 && idx < len(model.items)-1 {
								model.items[idx], model.items[idx+1] = model.items[idx+1], model.items[idx]
								refreshTable()
								tableView.SetCurrentIndex(idx + 1)
							}
						},
					},
					PushButton{
						Text: "Remove",
						OnClicked: func() {
							idx := tableView.CurrentIndex()
							if idx >= 0 && idx < len(model.items) {
								model.items = append(model.items[:idx], model.items[idx+1:]...)
								refreshTable()
								if idx < len(model.items) {
									tableView.SetCurrentIndex(idx)
								} else if len(model.items) > 0 {
									tableView.SetCurrentIndex(len(model.items) - 1)
								}
							}
						},
					},
					HSpacer{}, // Push Clear All to the right
					PushButton{
						Text: "Clear All",
						OnClicked: func() {
							model.items = nil
							refreshTable()
						},
					},
				},
			},

			// Primary Action Zone
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					HSpacer{},
					PushButton{
						Text: "Merge PDFs Now",
						Font: Font{PointSize: 10, Bold: true},
						OnClicked: func() {
							if len(model.items) < 2 {
								walk.MsgBox(mainWindow, "Attention", "Please add at least 2 PDF files to merge.", walk.MsgBoxIconWarning)
								return
							}

							dlg := walk.FileDialog{
								Title:  "Save Merged PDF As",
								Filter: "PDF Files (*.pdf)|*.pdf|All Files (*.*)|*.*",
							}

							if ok, err := dlg.ShowSave(mainWindow); err == nil && ok {
								// Ensure file name ends with .pdf
								outFile := ensurePDFExtension(dlg.FilePath)

								// Merge files using pdfcpu
								err := api.MergeCreateFile(getFilePaths(), outFile, false, nil)
								if err != nil {
									walk.MsgBox(mainWindow, "Error", fmt.Sprintf("Failed to merge PDFs:\n%v", err), walk.MsgBoxIconError)
									return
								}

								walk.MsgBox(mainWindow, "Success", fmt.Sprintf("PDFs merged successfully to:\n%s", outFile), walk.MsgBoxIconInformation)
							}
						},
					},
				},
			},
		},
	}.Run()
}

// Ensure output file has a .pdf extension
func ensurePDFExtension(path string) string {
	if strings.ToLower(filepath.Ext(path)) != ".pdf" {
		return path + ".pdf"
	}
	return path
}
