-- CalimeHVChoix: test addon. Prints what the choices files gave, and counts the loads.
-- Only standard calls are used: print, CreateFrame, RegisterEvent, SlashCmdList.
-- Read-only in game: no game action, no network.
local PREFIX = "CalimeHVChoix : "

-- Prints the values read from Choices and from Late.lua.
local function afficher(origine)
	print(PREFIX .. origine)

	if type(CalimeHVChoixChoices) == "table" then
		print(PREFIX .. "Choices : version = " .. tostring(CalimeHVChoixChoices.version)
			.. ", date = " .. tostring(CalimeHVChoixChoices.date))
		if type(CalimeHVChoixChoices.personnages) == "table" then
			for nom, valeur in pairs(CalimeHVChoixChoices.personnages) do
				print(PREFIX .. "personnage : " .. tostring(nom) .. " = " .. tostring(valeur))
			end
		else
			print(PREFIX .. "personnages : absent")
		end
	else
		print(PREFIX .. "Choices : table absente")
	end

	if CalimeHVChoixLate == nil then
		print(PREFIX .. "Late.lua absent")
	else
		print(PREFIX .. "Late : " .. tostring(CalimeHVChoixLate))
	end
end

-- Saved counters. Created the first time, then kept between sessions.
local function preparerDB()
	if type(CalimeHVChoixDB) ~= "table" then CalimeHVChoixDB = {} end
	if CalimeHVChoixDB.chargements == nil then CalimeHVChoixDB.chargements = 0 end
end

-- At login: count one load and copy the version read from Choices into the saved table.
local function auChargement()
	preparerDB()
	CalimeHVChoixDB.chargements = CalimeHVChoixDB.chargements + 1
	if type(CalimeHVChoixChoices) == "table" then
		CalimeHVChoixDB.version = CalimeHVChoixChoices.version
	end
	print(PREFIX .. "chargements : " .. tostring(CalimeHVChoixDB.chargements))
	afficher("au chargement")
end

local ev = CreateFrame("Frame")
ev:RegisterEvent("PLAYER_LOGIN")
ev:SetScript("OnEvent", function(_, event)
	if event == "PLAYER_LOGIN" then
		auChargement()
	end
end)

-- Slash command: prints the same values again, without counting.
SLASH_CALCHOIX1 = "/calchoix"
SlashCmdList["CALCHOIX"] = function()
	preparerDB()
	print(PREFIX .. "chargements : " .. tostring(CalimeHVChoixDB.chargements)
		.. ", version sauvegardee : " .. tostring(CalimeHVChoixDB.version))
	afficher("à la demande")
end
