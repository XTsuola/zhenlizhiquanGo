package controllers

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	my "go_project/config"
	"go_project/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const moheStaticRoot = "static/moheImg"
const moheURLPrefix = "/moheImg"

var moheFileNameRe = regexp.MustCompile(`^(\d+)\.(?i:jpg|jpeg|png|webp)$`)

func heroKeyFromImg(img string) string {
	s := strings.TrimPrefix(strings.TrimSpace(img), "/")
	ext := filepath.Ext(s)
	if ext != "" {
		s = strings.TrimSuffix(s, ext)
	}
	return strings.ToLower(s)
}

// EnsureMohe 建表，按 hero 同步魔盒英雄目录，并扫描已有图片入库
func EnsureMohe() error {
	if my.DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	if err := my.DB.AutoMigrate(&models.Mohe{}, &models.MoheImg{}); err != nil {
		return err
	}
	if err := os.MkdirAll(moheStaticRoot, 0o755); err != nil {
		return err
	}

	var heroes []models.HeroSelect
	if err := my.DB.Table("hero").Find(&heroes).Error; err != nil {
		return err
	}

	for _, h := range heroes {
		key := heroKeyFromImg(h.Img)
		if key == "" {
			continue
		}
		dir := filepath.Join(moheStaticRoot, key)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}

		var row models.Mohe
		err := my.DB.Where("heroId = ?", h.ID).Limit(1).Find(&row).Error
		if err != nil {
			return err
		}
		if row.ID == 0 {
			row = models.Mohe{
				HeroID:  h.ID,
				Name:    h.Name,
				Img:     h.Img,
				HeroKey: key,
			}
			if err := my.DB.Create(&row).Error; err != nil {
				return err
			}
		} else {
			updates := map[string]interface{}{
				"name":    h.Name,
				"img":     h.Img,
				"heroKey": key,
			}
			if err := my.DB.Model(&models.Mohe{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
				return err
			}
			row.Name = h.Name
			row.Img = h.Img
			row.HeroKey = key
		}

		if err := syncMoheFolder(row); err != nil {
			return err
		}
	}
	return nil
}

func syncMoheFolder(row models.Mohe) error {
	dir := filepath.Join(moheStaticRoot, row.HeroKey)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var existing []models.MoheImg
	if err := my.DB.Where("moheId = ?", row.ID).Find(&existing).Error; err != nil {
		return err
	}
	have := make(map[string]struct{}, len(existing))
	for _, img := range existing {
		if img.File != "" {
			have[img.File] = struct{}{}
		}
	}

	type fileItem struct {
		seq  int
		file string
		url  string
	}
	found := make([]fileItem, 0)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		m := moheFileNameRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		if _, ok := have[name]; ok {
			continue
		}
		seq, _ := strconv.Atoi(m[1])
		found = append(found, fileItem{
			seq:  seq,
			file: name,
			url:  moheURLPrefix + "/" + row.HeroKey + "/" + name,
		})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].seq < found[j].seq })

	for _, f := range found {
		img := models.MoheImg{
			MoheID:  row.ID,
			HeroKey: row.HeroKey,
			Seq:     f.seq,
			Name:    fmt.Sprintf("阵容%d", f.seq),
			File:    f.file,
			Url:     f.url,
		}
		if err := my.DB.Create(&img).Error; err != nil {
			return err
		}
	}
	var remain int64
	if err := my.DB.Model(&models.MoheImg{}).Where("moheId = ?", row.ID).Count(&remain).Error; err != nil {
		return err
	}
	return my.DB.Model(&models.Mohe{}).Where("id = ?", row.ID).Update("count", remain).Error
}

func loadMoheImages(moheID int) ([]models.MoheImg, error) {
	var imgs []models.MoheImg
	err := my.DB.Where("moheId = ?", moheID).Order("seq asc").Find(&imgs).Error
	return imgs, err
}

func toMoheListItem(row models.Mohe, imgs []models.MoheImg) models.MoheListItem {
	views := make([]models.MoheImageView, 0, len(imgs))
	for _, img := range imgs {
		name := strings.TrimSpace(img.Name)
		if name == "" {
			name = fmt.Sprintf("阵容%d", img.Seq)
		}
		views = append(views, models.MoheImageView{
			ID:   img.ID,
			Seq:  img.Seq,
			Name: name,
			Url:  img.Url,
		})
	}
	return models.MoheListItem{
		ID:      row.ID,
		HeroID:  row.HeroID,
		Name:    row.Name,
		Img:     row.Img,
		HeroKey: row.HeroKey,
		Count:   row.Count,
		Images:  views,
	}
}

// moheList 魔盒通关英雄列表（按通关次数降序）
func moheList(c *gin.Context) {
	var rows []models.Mohe
	if err := my.DB.Order("count desc, id asc").Find(&rows).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	data := make([]models.MoheListItem, 0, len(rows))
	for _, row := range rows {
		imgs, err := loadMoheImages(row.ID)
		if err != nil {
			MyErr(err.Error(), c)
			return
		}
		data = append(data, toMoheListItem(row, imgs))
	}
	SearchList("查询成功", c, data)
}

// moheImages 单个英雄通关图
func moheImages(c *gin.Context) {
	heroKey := strings.TrimSpace(c.Query("heroKey"))
	moheID := queryInt(c, "id")
	var row models.Mohe
	q := my.DB.Model(&models.Mohe{})
	if moheID > 0 {
		q = q.Where("id = ?", moheID)
	} else if heroKey != "" {
		q = q.Where("heroKey = ?", heroKey)
	} else {
		BadRequest("缺少 id 或 heroKey", c)
		return
	}
	if err := q.Limit(1).Find(&row).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	if row.ID == 0 {
		BadRequest("未找到该英雄", c)
		return
	}
	imgs, err := loadMoheImages(row.ID)
	if err != nil {
		MyErr(err.Error(), c)
		return
	}
	SearchOne("查询成功", c, toMoheListItem(row, imgs))
}

// moheUpload 上传通关阵容图：form-data 字段 file + name + heroKey 或 moheId
func moheUpload(c *gin.Context) {
	heroKey := strings.TrimSpace(c.PostForm("heroKey"))
	moheID, _ := strconv.Atoi(strings.TrimSpace(c.PostForm("moheId")))
	imgName := strings.TrimSpace(c.PostForm("name"))

	var row models.Mohe
	q := my.DB.Model(&models.Mohe{})
	if moheID > 0 {
		q = q.Where("id = ?", moheID)
	} else if heroKey != "" {
		q = q.Where("heroKey = ?", heroKey)
	} else {
		BadRequest("缺少 moheId 或 heroKey", c)
		return
	}
	if err := q.Limit(1).Find(&row).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	if row.ID == 0 {
		BadRequest("未找到该英雄，请先同步魔盒数据", c)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		BadRequest("请选择图片文件", c)
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		BadRequest("仅支持 jpg/png/webp", c)
		return
	}
	if ext == ".jpeg" {
		ext = ".jpg"
	}

	var maxSeq int
	if err := my.DB.Raw("SELECT COALESCE(MAX(seq), 0) FROM mohe_img WHERE moheId = ?", row.ID).Scan(&maxSeq).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	seq := maxSeq + 1
	if imgName == "" {
		imgName = fmt.Sprintf("阵容%d", seq)
	}
	if len([]rune(imgName)) > 64 {
		BadRequest("图片名称过长", c)
		return
	}
	fileName := fmt.Sprintf("%d%s", seq, ext)
	dir := filepath.Join(moheStaticRoot, row.HeroKey)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		MyErr(err.Error(), c)
		return
	}
	dst := filepath.Join(dir, fileName)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		MyErr(err.Error(), c)
		return
	}

	img := models.MoheImg{
		MoheID:  row.ID,
		HeroKey: row.HeroKey,
		Seq:     seq,
		Name:    imgName,
		File:    fileName,
		Url:     moheURLPrefix + "/" + row.HeroKey + "/" + fileName,
	}
	if err := my.DB.Create(&img).Error; err != nil {
		_ = os.Remove(dst)
		MyErr(err.Error(), c)
		return
	}
	newCount := row.Count + 1
	if err := my.DB.Model(&models.Mohe{}).Where("id = ?", row.ID).Update("count", newCount).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	row.Count = newCount
	imgs, err := loadMoheImages(row.ID)
	if err != nil {
		MyErr(err.Error(), c)
		return
	}
	SearchOne("上传成功", c, toMoheListItem(row, imgs))
}

// moheDelete 删除通关图：JSON { id }
func moheDelete(c *gin.Context) {
	params, ok := bindJSON[struct {
		ID int `json:"id"`
	}](c)
	if !ok {
		return
	}
	if params.ID <= 0 {
		BadRequest("缺少图片 id", c)
		return
	}

	var img models.MoheImg
	if err := my.DB.Where("id = ?", params.ID).Limit(1).Find(&img).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	if img.ID == 0 {
		BadRequest("图片不存在", c)
		return
	}

	var row models.Mohe
	if err := my.DB.Where("id = ?", img.MoheID).Limit(1).Find(&row).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	if row.ID == 0 {
		BadRequest("未找到对应英雄", c)
		return
	}

	filePath := filepath.Join(moheStaticRoot, img.HeroKey, img.File)
	if err := my.DB.Where("id = ?", img.ID).Delete(&models.MoheImg{}).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	_ = os.Remove(filePath)

	var remain int64
	if err := my.DB.Model(&models.MoheImg{}).Where("moheId = ?", row.ID).Count(&remain).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	if err := my.DB.Model(&models.Mohe{}).Where("id = ?", row.ID).Update("count", remain).Error; err != nil {
		MyErr(err.Error(), c)
		return
	}
	row.Count = int(remain)
	imgs, err := loadMoheImages(row.ID)
	if err != nil {
		MyErr(err.Error(), c)
		return
	}
	SearchOne("删除成功", c, toMoheListItem(row, imgs))
}

// moheAddAll 按 mohe.json 重置通关图，并把 mohe.count 写成对应 images 长度。
// 清空与写入在同一事务里，请求失败时原数据保留。
func moheAddAll(c *gin.Context) {
	params, ok := bindJSON[models.BatchData[models.MoheListItem]](c)
	if !ok {
		return
	}
	var imgCount int
	err := my.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id > ?", 0).Delete(&models.MoheImg{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Mohe{}).Where("id > ?", 0).Update("count", 0).Error; err != nil {
			return err
		}
		for _, item := range params.Data {
			row, err := findMoheRow(tx, item)
			if err != nil {
				return err
			}
			heroKey := row.HeroKey
			if heroKey == "" {
				heroKey = item.HeroKey
			}
			for i, img := range item.Images {
				seq := img.Seq
				if seq <= 0 {
					seq = i + 1
				}
				name := strings.TrimSpace(img.Name)
				if name == "" {
					name = fmt.Sprintf("阵容%d", seq)
				}
				fileName := ""
				if img.Url != "" {
					fileName = path.Base(img.Url)
				}
				rec := models.MoheImg{
					MoheID:  row.ID,
					HeroKey: heroKey,
					Seq:     seq,
					Name:    name,
					File:    fileName,
					Url:     img.Url,
				}
				if err := tx.Create(&rec).Error; err != nil {
					return err
				}
				imgCount++
			}
			if err := tx.Model(&models.Mohe{}).Where("id = ?", row.ID).Update("count", len(item.Images)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		MyErr(err.Error(), c)
		return
	}
	HandleOk(c, fmt.Sprintf("重置成功，写入 %d 张通关图", imgCount))
}

func findMoheRow(tx *gorm.DB, item models.MoheListItem) (models.Mohe, error) {
	heroID := item.HeroID
	if heroID == 0 {
		heroID = item.ID
	}
	var row models.Mohe
	if heroID > 0 {
		if err := tx.Where("heroId = ?", heroID).Limit(1).Find(&row).Error; err != nil {
			return row, err
		}
	}
	if row.ID == 0 && item.ID > 0 {
		if err := tx.Where("id = ?", item.ID).Limit(1).Find(&row).Error; err != nil {
			return row, err
		}
	}
	if row.ID == 0 {
		return row, fmt.Errorf("未找到英雄 heroId=%d", heroID)
	}
	return row, nil
}

// moheSync 手动触发从 hero 同步
func moheSync(c *gin.Context) {
	if err := EnsureMohe(); err != nil {
		MyErr(err.Error(), c)
		return
	}
	HandleOk(c, "同步成功")
}
