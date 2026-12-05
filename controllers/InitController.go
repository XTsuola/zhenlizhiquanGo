package controllers

import (
	"github.com/gin-gonic/gin"
)

// newEngine 创建 Release 模式的 Gin 引擎
func newEngine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	return gin.Default()
}

var R = newEngine()

// InitController 注册全部 HTTP 路由
func InitController() {
	R.GET("/", func(c *gin.Context) {
		c.String(200, "服务运行中")
	})

	// card / card diy  卡牌/创意卡牌
	R.GET("/card/list", cardList)
	R.GET("/cardAll/list", cardAllList)
	R.POST("/card/add", cardAdd)
	R.POST("/card/gradeUpdate", cardGradeUpdate)
	R.POST("/card/tagUpdate", cardTagUpdate)
	R.GET("/cardDiy/list", cardDiyList)
	R.POST("/cardDiy/add", cardDiyAdd)
	R.POST("/cardDiy/addAll", cardDiyAddAll)
	R.POST("/cardDiy/update", cardDiyUpdate)
	R.POST("/cardDiy/updateTemp", cardDiyUpdateTemp)

	// shenqi / hero / shard 神器/英雄/碎片
	R.GET("/shenqi/list", shenqiList)
	R.POST("/shenqi/add", shenqiAdd)
	R.GET("/hero/list", heroList)
	R.POST("/hero/add", heroAdd)
	R.POST("/hero/agentAdd", agentAdd)

	// frequency 卡组
	R.GET("/frequency/cardsAll", frequencyCardsAll)
	R.GET("/frequency/cardsDetail", frequencyCardsDetail)
	R.POST("/frequency/cardsAdd", frequencyCardsAdd)
	R.POST("/frequency/cardsUpdate", frequencyCardsUpdate)
	R.POST("/frequency/cardsUpdateTemp", frequencyCardsUpdateTemp)
	R.DELETE("/frequency/cardsDelete", frequencyCardsDelete)
	R.POST("/frequency/cardsAddAll", frequencyCardsAddAll)
	R.POST("/frequency/passwordAdd", frequencyPasswordAdd)
	R.GET("/frequency/passwordList", frequencyPasswordList)
	R.DELETE("/frequency/passwordDelete", frequencyPasswordDelete)

	// skin / skin diy 皮肤/创意皮肤
	R.GET("/skin/list", skinList)
	R.POST("/skin/add", skinAdd)
	R.GET("/skinDiy/list", skinDiyList)
	R.POST("/skinDiy/add", skinDiyAdd)
	R.POST("/skinDiy/addAll", skinDiyAddAll)
	R.POST("/skinDiy/update", skinDiyUpdate)
	R.POST("/skinDiy/updateTemp", skinDiyUpdateTemp)

	// qingshu 情书游戏
	R.GET("/qingshu/getMap", qingshuGetMap)
	R.GET("/qingshu/reset", qingshuReset)
	R.POST("/qingshu/updateUsername", userNameUpdate)

	// shijiesai 世界赛
	R.GET("/shijiesai/list", shijiesaiList)
	R.GET("/shijiesai/allList", shijiesaiAllList)
	R.GET("/shijiesai/select", shijiesaiSelect)
	R.POST("/shijiesai/add", shijiesaiAdd)
	R.POST("/shijiesai/update", shijiesaiUpdate)
	R.DELETE("/shijiesai/delete", shijiesaiDelete)
	R.POST("/shijiesai/addList", shijiesaiAddList)

	// note / log  留言/日志
	R.GET("/note/list", noteList)
	R.POST("/note/add", noteAdd)
	R.DELETE("/note/delete", noteDelete)
	R.GET("/log/list", logList)
	R.GET("/log/add", logAdd)

	// question / answer 问题/答案
	R.GET("/question/list", questionList)
	R.POST("/question/add", questionAdd)
	R.GET("/question/detail", questionDetail)
	R.POST("/question/addAll", questionAddAll)
	R.GET("/answer/list", answerList)
	R.POST("/answer/add", answerAdd)
	R.POST("/answer/addAll", answerAddAll)
	R.GET("/answer/allList", answerAllList)

	// member 成员
	R.GET("/member/list", memberList)
	R.POST("/member/add", memberAdd)
	R.POST("/member/update/:id/", memberUpdate)
	R.POST("/member/addAll", memberAddAll)
	R.DELETE("/member/delete/:id/", memberDelete)
	R.GET("/memberReward/list/", memberRewardList)

	// mohe 魔盒通关
	R.GET("/mohe/list", moheList)
	R.GET("/mohe/images", moheImages)
	R.POST("/mohe/upload", moheUpload)
	R.POST("/mohe/delete", moheDelete)
	R.POST("/mohe/sync", moheSync)
	R.POST("/mohe/addAll", moheAddAll)

	// duel 人魔对战。实时操作走 GET /duel/ws?userId=&roomId=
	R.GET("/duel/cards", duelCards)
	R.GET("/duel/name/check", duelNameCheck)
	R.GET("/duel/room/list", duelRoomList)
	R.GET("/duel/room/detail", duelRoomDetail)
	R.POST("/duel/room/create", duelRoomCreate)
	R.POST("/duel/room/join", duelRoomJoin)
	R.POST("/duel/pick", duelPick)
	R.POST("/duel/place", duelPlace)
	R.POST("/duel/recall", duelRecall)
	R.POST("/duel/end", duelEnd)
	R.POST("/duel/resign", duelResign)
	R.POST("/duel/restart", duelRestart)

	// AI（需配置环境变量 ARK_API_KEY）
	// R.POST("/ai/query", aiQueryHandler)
}
