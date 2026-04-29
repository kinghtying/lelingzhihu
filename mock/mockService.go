package mock

import (
	"ElderCare/models"
	"math/rand"
	"strconv"
	"time"

	"github.com/beego/beego/v2/client/orm"
	"github.com/google/uuid"
)

var surnameList = []string{
	"赵", "钱", "孙", "李", "周", "吴", "郑", "王",
	"冯", "陈", "褚", "卫", "蒋", "沈", "韩", "杨",
	"朱", "秦", "尤", "许", "何", "吕", "施", "张",
	"孔", "曹", "严", "华", "金", "魏", "陶", "姜",
	"戚", "谢", "邹", "喻", "柏", "水", "窦", "章",
	"云", "苏", "潘", "葛", "奚", "范", "彭", "郎",
	"鲁", "韦", "昌", "马", "苗", "凤", "花", "方",
	"俞", "任", "袁", "柳", "酆", "鲍", "史", "唐",
}

var nameList = []string{
	"伟", "芳", "娜", "楠", "敏", "静", "丽", "强",
	"磊", "军", "洋", "勇", "艳", "杰", "娟", "涛",
	"明", "超", "秀", "辉", "霞", "平", "刚", "英",
	"芳", "娜", "秀", "娟", "英", "华", "慧", "婷",
	"波", "宁", "安", "岩", "松", "竹", "梅", "雁",
	"航", "天", "昊", "翔", "宇", "文", "武", "思",
	"豪", "杰", "峰", "林", "泉", "溪", "川", "洲",
	"翰", "墨", "书", "画", "琴", "棋", "诗", "酒",
}

// LoadMorePatientAccount 生成模拟用户账户并插入数据库
func LoadMoreUserAccount(number int) {
	o := orm.NewOrm()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < number; i++ {
		surname := surnameList[rand.Intn(len(surnameList))]
		var name string
		if rand.Intn(2) == 0 {
			name = nameList[rand.Intn(len(nameList))]
		} else {
			name = nameList[rand.Intn(len(nameList))] + nameList[rand.Intn(len(nameList))]
		}
		username := surname + name
		sex := []string{"男", "女"}[rand.Intn(2)]
		phone := strconv.Itoa(rand.Intn(9000000000) + 10000000000)
		age := rand.Intn(41) + 50
		home := "xxx社区xx幢xxx号"
		newUUID := uuid.New()

		account := models.Account{
			Username:   username,
			Password:   "123456", // 默认密码
			Role:       "user",
			Uuid:       newUUID.String(),
			Sex:        sex,
			Phone:      phone,
			HomeAddr:   home,
			Age:        age,
			CreateTime: time.Now().Format("2006-01-02 15:04:05"),
		}

		// 插入数据库
		_, err := o.Insert(&account)
		if err != nil {
			panic(err)
		}
	}
}

// LoadMoreDoctorAccount 生成模拟员工账户并插入数据库
func LoadMoreEmployeeAccount(number int) {
	o := orm.NewOrm()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < number; i++ {
		surname := surnameList[rand.Intn(len(surnameList))]
		var name string
		if rand.Intn(2) == 0 {
			name = nameList[rand.Intn(len(nameList))]
		} else {
			name = nameList[rand.Intn(len(nameList))] + nameList[rand.Intn(len(nameList))]
		}
		username := surname + name
		sex := []string{"男", "女"}[rand.Intn(2)]
		phone := strconv.Itoa(rand.Intn(9000000000) + 10000000000)
		newUUID := uuid.New()

		account := models.Account{
			Username:   username,
			Password:   "123456", // 默认密码
			Role:       "employee",
			Uuid:       newUUID.String(),
			Sex:        sex,
			Phone:      phone,
			HomeAddr:   "",
			CreateTime: time.Now().Format("2006-01-02 15:04:05"),
			Status:     true,
		}

		// 插入数据库
		_, err := o.Insert(&account)
		if err != nil {
			panic(err)
		}
	}
}
