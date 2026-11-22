-- Vord Cockpit: preme i pulsanti del cockpit toccati sul tablet e dice all'agent in che aereo sei seduto.
-- Messo dall'agent in Saved Games\DCS\Scripts\VordCockpit\ e caricato da Export.lua. Senza agent non fa niente.
--
--   agent → qui   UDP 127.0.0.1:47111   «dev comando valore»   (GetDevice(dev):performClickableAction)
--   qui → agent   UDP 127.0.0.1:47113   «AEREO <nome>»         una volta al secondo
local vc = {}

local ok, socket = pcall(function()
	package.path = package.path .. ";" .. lfs.currentdir() .. "/LuaSocket/?.lua"
	package.cpath = package.cpath .. ";" .. lfs.currentdir() .. "/LuaSocket/?.dll"
	return require("socket")
end)
if not ok or not socket then
	return
end

local primaInizio, primaFotogramma, primaFine = LuaExportStart, LuaExportAfterNextFrame, LuaExportStop

local function apri()
	vc.rx = socket.udp()
	vc.rx:setsockname("127.0.0.1", 47111)
	vc.rx:settimeout(0)
	vc.tx = socket.udp()
	vc.tx:setpeername("127.0.0.1", 47113)
	vc.tx:settimeout(0)
	vc.ultimo = -1e9
end

local function giro()
	if not vc.rx then
		return
	end
	for _ = 1, 64 do
		local m = vc.rx:receive()
		if not m then
			break
		end
		local dev, cmd, val = m:match("^(%d+) (%d+) (%-?[%d%.]+)")
		if dev then
			local d = GetDevice(tonumber(dev))
			if d then
				d:performClickableAction(tonumber(cmd), tonumber(val))
			end
		end
	end
	local t = os.clock()
	if t - vc.ultimo >= 1 then
		vc.ultimo = t
		local s = LoGetSelfData()
		vc.tx:send("AEREO " .. ((s and s.Name) or "") .. "\n")
	end
end

function LuaExportStart()
	if primaInizio then
		pcall(primaInizio)
	end
	pcall(apri)
end

function LuaExportAfterNextFrame()
	if primaFotogramma then
		pcall(primaFotogramma)
	end
	pcall(giro)
end

function LuaExportStop()
	pcall(function()
		if vc.tx then
			vc.tx:send("AEREO \n")
			vc.tx:close()
		end
		if vc.rx then
			vc.rx:close()
		end
		vc.rx, vc.tx = nil, nil
	end)
	if primaFine then
		pcall(primaFine)
	end
end
