package scene

import "math"

func hash(keys ...int) float64 {
	h := uint64(1469598103934665603)
	for _, k := range keys {
		h ^= uint64(k)
		h *= 1099511628211
		h ^= h >> 29
	}
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return float64(h>>11) / float64(1<<53)
}

func noise1(x float64, seed int) float64 {
	i := math.Floor(x)
	f := x - i
	u := f * f * (3 - 2*f)
	a, b := hash(int(i), seed), hash(int(i)+1, seed)
	return a + (b-a)*u
}

func fbm1(x float64, seed, octaves int) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for o := range octaves {
		sum += noise1(x*math.Pow(2, float64(o)), seed+o*101) * amp
		norm += amp
		amp /= 2
	}
	return sum / norm
}

func wrap(v, n float64) float64 {
	m := math.Mod(v, n)
	if m < 0 {
		m += n
	}
	return m
}

func pulse(phase float64) float64 {
	return 0.5 + 0.5*math.Sin(phase)
}

func smoothstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func pick(ramp string, v float64) rune {
	rs := []rune(ramp)
	i := int(math.Max(0, math.Min(1, v)) * float64(len(rs)-1))
	return rs[i]
}
