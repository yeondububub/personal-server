package automation

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func NormalizeSchedule(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	switch strings.ToLower(s) {
	case "hourly":
		s = "0 * * * *"
	case "every_6h":
		s = "0 */6 * * *"
	case "daily_03":
		s = "0 3 * * *"
	case "weekly_sun_03":
		s = "0 3 * * 0"
	}
	if _, err := parseCron(s); err != nil {
		return "", err
	}
	return s, nil
}

type cronExpr struct {
	min   [60]bool
	hour  [24]bool
	dom   [32]bool
	month [13]bool
	dow   [7]bool
}

func parseCron(expr string) (cronExpr, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return cronExpr{}, errors.New("크론 표현식은 5개 필드(분 시 일 월 요일)여야 합니다")
	}
	var c cronExpr
	if err := fillCronField(fields[0], 0, 59, c.min[:]); err != nil {
		return c, err
	}
	if err := fillCronField(fields[1], 0, 23, c.hour[:]); err != nil {
		return c, err
	}
	if err := fillCronField(fields[2], 1, 31, c.dom[:]); err != nil {
		return c, err
	}
	if err := fillCronField(fields[3], 1, 12, c.month[:]); err != nil {
		return c, err
	}
	if err := fillCronField(fields[4], 0, 6, c.dow[:]); err != nil {
		return c, err
	}
	return c, nil
}

func fillCronField(field string, minVal, maxVal int, target []bool) error {
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return errors.New("잘못된 크론 필드입니다")
		}
		step := 1
		rangePart := part
		if idx := strings.Index(part, "/"); idx >= 0 {
			var err error
			step, err = strconv.Atoi(part[idx+1:])
			if err != nil || step <= 0 {
				return errors.New("잘못된 크론 간격(step)입니다")
			}
			rangePart = part[:idx]
		}
		start, end := minVal, maxVal
		if rangePart != "*" {
			if dash := strings.Index(rangePart, "-"); dash >= 0 {
				a, err1 := strconv.Atoi(rangePart[:dash])
				b, err2 := strconv.Atoi(rangePart[dash+1:])
				if err1 != nil || err2 != nil || a < minVal || b > maxVal || a > b {
					return errors.New("잘못된 크론 범위입니다")
				}
				start, end = a, b
			} else {
				v, err := strconv.Atoi(rangePart)
				if err != nil {
					return errors.New("잘못된 크론 숫자입니다")
				}
				if maxVal == 6 && v == 7 {
					v = 0
				}
				if v < minVal || v > maxVal {
					return errors.New("크론 값이 허용 범위를 벗어났습니다")
				}
				start = v
				if !strings.Contains(part, "/") {
					end = v
				}
			}
		}
		for v := start; v <= end; v += step {
			target[v] = true
		}
	}
	return nil
}

func CronMatches(expr string, t time.Time) bool {
	c, err := parseCron(expr)
	if err != nil {
		return false
	}
	return c.min[t.Minute()] &&
		c.hour[t.Hour()] &&
		c.dom[t.Day()] &&
		c.month[int(t.Month())] &&
		c.dow[int(t.Weekday())]
}
