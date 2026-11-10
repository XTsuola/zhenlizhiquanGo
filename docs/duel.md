# 人魔对战

两人在线对战。牌局在服务端结算，HTTP 负责房间和操作，WebSocket 把各自视角推给双方。

默认地址 `http://localhost:8002`。环境变量 `ADDR` 可改监听端口。

## 规则

- 生命 30。每轮布阵开始时，双方法力上限同时 +1 并回满。第一轮因此是 2，最高 10。
- 起手 4 张。第一轮双方都不摸牌，之后每轮各摸 1 张。牌库空了就不再摸。
- 阵营 `renzu` 人族、`mozu` 魔族。两人可以选相同阵营。没有先手、后手。
- 双方同时把牌放进自己的九宫格，费用从自己的法力扣除。本轮刚放下的单位可收回（退还法力）。各自点「出击」锁定；两人都出击后才结算伤害。布阵阶段对手看不到本轮新放单位。
- 结算顺序按行：前排 `0→1→2`，再中排 `3→4→5`，再后排 `6→7→8`。某一格打死英雄也不会取消后续格子。
  - 同一格双方都有单位：互撞扣生命，生命不大于 0 则离场。
  - 只有一方该格有单位：打对方该列当前最靠前的单位（互撞）；对方该列已空则按攻击力打英雄。
- 双方英雄都到 0 时算平局，`winner` 为空。只有一方到 0 时另一方位获胜。
- 九宫格下标：`0-2` 前排，`3-5` 中排，`6-8` 后排。同一列是 `n`、`n+3`、`n+6`，小号在前。

卡池每种 20 张，服务启动时写入 `duel_card`。表里已有数据则不会覆盖。

| 费用 | 人族 | 攻/血 | 技能 | 张数 | 魔族 | 攻/血 | 技能 | 张数 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2 | 士兵 | 2/2 |  | 6 | 魔兵 | 3/1 |  | 6 |
| 2 | 战士 | 3/1 |  | 4 | 魔爪 | 4/1 |  | 4 |
| 3 | 骑兵 | 4/4 |  | 3 | 魔骑 | 5/3 |  | 3 |
| 4 | 剑圣 | 7/2 | 连击 | 1 | 魔刃 | 8/1 | 践踏 | 1 |
| 4 | 法师 | 5/3 |  | 2 | 术士 | 6/2 |  | 2 |
| 5 | 火炮 | 5/8 |  | 2 | 魔炮 | 6/7 |  | 2 |
| 6 | 城堡 | 11/11 | 护甲1 | 1 | 魔塔 | 12/10 |  | 1 |
| 8 | 国王 | 15/15 | 群体友军攻击+1，生命+1，获得践踏 | 1 | 魔王 | 16/14 | 群体友军攻击+5 | 1 |

技能：`践踏` 伤害沿该列前→后溢出并可打英雄；`护甲X` 抵消 X 点伤害；`连击` 进攻两次。

## 数据表

`duel_card`：卡牌模板。`faction`、`cost`、`name`、`att`、`life`、`count`。

`duel_room`：一间房。

| 字段 | 含义 |
| --- | --- |
| status | `waiting` 等人，`picking` 选阵营，`battle` 对战中，`over` 已结束 |
| player1 / player2 | 双方 `userId`。创建者是座位 1 |
| name1 / name2 | 显示名，最长 16 个字 |
| faction1 / faction2 | `renzu` 或 `mozu` |
| turn | 当前回合数（从 1 起）。未开战为 0 |
| winner | 获胜座位 `"1"` 或 `"2"`，未结束为空 |
| battleLog | 最近一条中性记录 |
| state | 双方牌库、手牌、九宫格的 JSON，接口不下发原文 |

## 通用响应

成功：

```json
{ "code": 200, "msg": "操作成功", "data": {} }
```

参数或规则错误是 HTTP 400，`code` 为 400。数据库错误是 HTTP 500，`code` 为 500。`msg` 为中文原因，例如「你已结束布阵」「法力不足」「房间已满」。

## 对局流程

1. `POST /duel/room/create` 得到 `data.id`。
2. 对手 `POST /duel/room/join`。
3. 双方连接 `GET /duel/ws?userId=&roomId=`。
4. 双方 `pick`。都选完后状态变为 `battle`，两人同时可以出牌。
5. 各自 `place` / `recall` 调整本轮布阵，再 `end`（出击）。只有一方出击时不结算；两人都 `end` 后才结算伤害，然后进入下一轮布阵。
6. 英雄生命到 0 后 `status` 为 `over`。双方都到 0 则 `winner` 为空。`restart` 清空阵营，回到 `picking`。

同一个 `userId` 再次 join，或重连 WebSocket，会回到原座位。换 `userId` 但昵称相同，也可 join 接管原座位。断线不结束对局；认输或终局后该局不能再同名重连。

## HTTP

除查询外，请求体都是 JSON。

### 卡池

`GET /duel/cards`

```json
{
  "code": 200,
  "data": {
    "factions": [
      {
        "id": "renzu",
        "name": "人族",
        "tone": "#1a6fa5",
        "desc": "稳健平衡",
        "cards": [
          { "id": 1, "faction": "renzu", "cost": 2, "name": "士兵", "att": 2, "life": 2, "count": 6 }
        ]
      }
    ]
  }
}
```

`tone` 可直接用作前端主题色。魔族为 `#c01b10`。

### 昵称查重

`GET /duel/name/check?name=甲&userId=a`

未结束对局里若已有**其他** `userId` 占用该昵称，返回 HTTP 400「昵称重名」。本人占用不算重名，可继续登录回房间。

### 等待中的房间

`GET /duel/room/list`

最多 50 条，按房间号倒序。`data` 为摘要数组，不含手牌。

### 创建房间

`POST /duel/room/create`

```json
{ "userId": "a", "name": "甲" }
```

`userId` 必填。`name` 为空时座位 1 显示「玩家1」。`data` 为该玩家视角，见下文「视角」。

### 加入房间

`POST /duel/room/join`

```json
{ "userId": "b", "name": "乙", "roomId": 1 }
```

已在房内的 `userId` 会直接拿回自己的视角。换了 `userId` 但昵称与座位上一致时，也可在未结束的对局里重连接管该座位（布阵/对战中均可）。认输或对局结束后返回「对局已结束」，不能再同名接管。房间两人已满且昵称对不上时返回「房间已满」。双方不要使用相同昵称。

### 读取房间

`GET /duel/room/detail?id=1&userId=a`

必须是房内玩家。返回内容和创建房间相同，是这一位玩家的视角。刷新页面用这个接口，对战中会按当前回合生成提示。

### 选择阵营

`POST /duel/pick`

```json
{ "userId": "a", "roomId": 1, "faction": "renzu" }
```

仅 `waiting` 或 `picking` 时可改。对战开始后不能改。

### 放置单位

`POST /duel/place`

```json
{ "userId": "a", "roomId": 1, "cardId": 12, "index": 0 }
```

`cardId` 是手牌里那张牌的 `id`，不是卡池模板 id。`index` 为 0 到 8。对战中双方都能放，格子要空着，法力要够。自己已经出击就不能再放。放下的单位带 `fresh: true`，对对手隐藏。

### 收回单位

`POST /duel/recall`

```json
{ "userId": "a", "roomId": 1, "index": 0 }
```

只可收回本轮 `fresh` 单位，退还法力并回手牌。已出击后不能收回。

### 出击

`POST /duel/end`

```json
{ "userId": "a", "roomId": 1 }
```

只锁定自己。对手还没出击时可以继续放牌/收回。双方都出击后结算本轮伤害；没分出胜负就双方一起回复法力、摸牌，进入下一轮。已经出击后再操作，返回「你已出击」。

### 认输

`POST /duel/resign`

```json
{ "userId": "a", "roomId": 1 }
```

仅 `battle` 可用。对手成为 `winner`。

### 再来一局

`POST /duel/restart`

```json
{ "userId": "a", "roomId": 1 }
```

仅 `over` 可用。两位玩家都留在房间，阵营和牌局清空，状态回到 `picking`。

## 视角

HTTP 的 `data` 和 WebSocket 的 `data` 都是这个结构。对手没有 `hand`，也看不到任何一方的牌库顺序。

```json
{
  "id": 1,
  "status": "battle",
  "youSeat": 1,
  "turn": 1,
  "round": 1,
  "youReady": false,
  "enemyReady": false,
  "winner": "",
  "msg": "双方布阵 · 法力 2/2，确认后出击",
  "events": [],
  "you": {
    "userId": "a",
    "name": "甲",
    "faction": "renzu",
    "hp": 30,
    "mana": 2,
    "maxMana": 2,
    "deck": 16,
    "handCount": 4,
    "hand": [{ "id": 3, "cost": 2, "name": "士兵", "att": 2, "life": 2 }],
    "grid": [null, null, null, null, null, null, null, null, null]
  },
  "enemy": {
    "userId": "b",
    "name": "乙",
    "faction": "mozu",
    "hp": 30,
    "mana": 0,
    "maxMana": 1,
    "deck": 16,
    "handCount": 4,
    "grid": [null, null, null, null, null, null, null, null, null]
  }
}
```

| 字段 | 含义 |
| --- | --- |
| youSeat | 自己的座位，1 或 2。和 `winner` 比较即可 |
| turn / round | 当前回合数，从 1 起 |
| youReady / enemyReady | 这一轮是否已出击 |
| winner | 空、`"1"` 或 `"2"`。双方同时阵亡时为空 |
| msg | 给这一位玩家看的一句提示 |
| deck | 剩余牌库张数 |
| hand | 只有自己有。放牌时用其中的 `id` |
| grid | 长度 9，空位为 `null`。自己的本轮新放单位带 `fresh`；对手视角在布阵中看不到对方的 `fresh` 单位 |

选阵营阶段还没有牌局，`you` / `enemy` 只有身份和阵营，没有 `grid`。对手未加入时没有 `enemy`。

### 交战事件

双方都 `end` 之后，这次响应和推送才带 `events`，并附带出击前场面 `revealYou` / `revealEnemy`（含本轮 `fresh` 单位），方便前端展示「本轮上阵」。交战按格子顺序 `0→8` 逐条播放。

对撞：

```json
{
  "kind": "trade",
  "col": 1,
  "atkName": "士兵",
  "defName": "魔兵",
  "attackerSeat": 0,
  "hitIds": [3, 21],
  "text": "「士兵」与「魔兵」在第 1 列交战"
}
```

打英雄：

```json
{
  "kind": "face",
  "col": 2,
  "atkName": "骑兵",
  "damage": 4,
  "attackerSeat": 1,
  "hitIds": [8],
  "text": "「骑兵」直击，造成 4 点伤害"
}
```

`col` 是 1 到 3。`hitIds` 是需要闪一下的单位 id。对撞时 `attackerSeat` 为 0；打英雄时是打出这一下的座位。

## WebSocket

`GET /duel/ws?userId=a&roomId=1`

`userId` 必须已经在这个房间里，否则升级前就返回 400。连接成功后服务端先推一帧当前视角。同一用户新连接会关掉旧连接。

客户端消息：

```json
{ "type": "pick", "faction": "mozu" }
{ "type": "place", "cardId": 12, "index": 4 }
{ "type": "recall", "index": 4 }
{ "type": "end" }
{ "type": "resign" }
{ "type": "restart" }
{ "type": "sync" }
```

身份以查询参数为准，消息体里的 `userId` 会被忽略。

服务端消息：

```json
{ "code": 200, "type": "state", "msg": "对手已加入，请选择阵营", "data": {} }
{ "code": 400, "type": "error", "msg": "你已出击" }
```

成功的操作会推给房间里两个连接，每人收到自己的 `data`。失败只回给发送者。`sync` 只给自己补一帧，不通知对手。

HTTP 的 pick、place、end、resign、restart、join 也会走同一条推送。一边用 HTTP、一边挂着 WebSocket 时，挂着的那一端同样会更新。
