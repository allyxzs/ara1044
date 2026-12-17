package main

// Trilingual UI dictionary. English is the default; PT and ES must keep the
// exact same key set (enforced by tests).
var I18N = map[string]map[string]string{
	"en": {
		"title": "Wind Energy Lab", "subtitle": "Spin scenarios in a violet wind tunnel — power curve, energy and capacity factor, all local.",
		"wind": "Wind speed", "blades": "Blades", "rotor": "Rotor diameter", "rated": "Rated power", "hours": "Hours",
		"power": "Power now", "energy": "Energy in period", "capacity": "Capacity factor", "co2": "CO₂ avoided (illustrative)",
		"curve": "Power curve", "status_calm": "Below cut-in: rotor parked", "status_producing": "Producing",
		"status_rated": "At rated power", "status_cutout": "Cut-out: shut down for safety",
		"note": "Simplified model (Cp 0.42, cut-in 3 m/s, cut-out 25 m/s). For learning and rough comparison — not engineering certification or a site study.",
		"local": "Local & private · 127.0.0.1:10440 · no cloud", "demo": "Reset to demo scenario",
	},
	"pt": {
		"title": "Laboratório de Energia Eólica", "subtitle": "Gire cenários num túnel de vento violeta — curva de potência, energia e fator de capacidade, tudo local.",
		"wind": "Velocidade do vento", "blades": "Pás", "rotor": "Diâmetro do rotor", "rated": "Potência nominal", "hours": "Horas",
		"power": "Potência agora", "energy": "Energia no período", "capacity": "Fator de capacidade", "co2": "CO₂ evitado (ilustrativo)",
		"curve": "Curva de potência", "status_calm": "Abaixo do cut-in: rotor parado", "status_producing": "Produzindo",
		"status_rated": "Na potência nominal", "status_cutout": "Cut-out: desligada por segurança",
		"note": "Modelo simplificado (Cp 0,42, cut-in 3 m/s, cut-out 25 m/s). Para aprender e comparar por alto — não é certificação de engenharia nem estudo de sítio.",
		"local": "Local e privado · 127.0.0.1:10440 · sem nuvem", "demo": "Voltar ao cenário demo",
	},
	"es": {
		"title": "Laboratorio de Energía Eólica", "subtitle": "Gira escenarios en un túnel de viento violeta — curva de potencia, energía y factor de capacidad, todo local.",
		"wind": "Velocidad del viento", "blades": "Palas", "rotor": "Diámetro del rotor", "rated": "Potencia nominal", "hours": "Horas",
		"power": "Potencia ahora", "energy": "Energía en el periodo", "capacity": "Factor de capacidad", "co2": "CO₂ evitado (ilustrativo)",
		"curve": "Curva de potencia", "status_calm": "Bajo el cut-in: rotor detenido", "status_producing": "Produciendo",
		"status_rated": "En potencia nominal", "status_cutout": "Cut-out: apagada por seguridad",
		"note": "Modelo simplificado (Cp 0,42, cut-in 3 m/s, cut-out 25 m/s). Para aprender y comparar a grandes rasgos — no es certificación de ingeniería ni estudio de sitio.",
		"local": "Local y privado · 127.0.0.1:10440 · sin nube", "demo": "Volver al escenario demo",
	},
}
