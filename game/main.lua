-- Restory MVP: верстак, устройство, 4 винта (кликер разборки)
local W, H = 960, 540

local screws = {}
local removed = 0
local state = "disassemble"

local function resetScrews()
    screws = {
        {x = 360, y = 200, r = 16, removed = false},
        {x = 600, y = 200, r = 16, removed = false},
        {x = 360, y = 380, r = 16, removed = false},
        {x = 600, y = 380, r = 16, removed = false},
    }
    removed = 0
    state = "disassemble"
end

function love.load()
    love.graphics.setDefaultFilter("nearest", "nearest")
    love.graphics.setBackgroundColor(0.12, 0.13, 0.16)
    resetScrews()
end

function love.update(dt)
    -- пока ничего, логика в mousepressed
end

function love.draw()
    -- верстак
    love.graphics.setColor(0.25, 0.20, 0.15)
    love.graphics.rectangle("fill", 0, 360, W, H - 360)

    -- устройство (приставка) — прямоугольник
    love.graphics.setColor(0.35, 0.37, 0.42)
    love.graphics.rectangle("fill", 300, 140, 360, 300, 12, 12)
    love.graphics.setColor(0.20, 0.22, 0.26)
    love.graphics.rectangle("line", 300, 140, 360, 300, 12, 12)

    -- винты
    for _, s in ipairs(screws) do
        if not s.removed then
            love.graphics.setColor(0.75, 0.75, 0.80)
            love.graphics.circle("fill", s.x, s.y, s.r)
            love.graphics.setColor(0.30, 0.30, 0.35)
            love.graphics.line(s.x - 8, s.y, s.x + 8, s.y)
            love.graphics.line(s.x, s.y - 8, s.x, s.y + 8)
        else
            love.graphics.setColor(0.15, 0.15, 0.18)
            love.graphics.circle("line", s.x, s.y, s.r)
        end
    end

    -- HUD
    love.graphics.setColor(1, 1, 1)
    love.graphics.print("Винты: " .. removed .. "/4", 20, 20)
    if state == "disassemble" then
        love.graphics.print("Тапай по винтам, чтобы открутить", 20, 50)
    elseif state == "open" then
        love.graphics.print("Крышка снята! Дальше — чистка", 20, 50)
    end
end

function love.mousepressed(x, y, button)
    if state ~= "disassemble" then return end
    for _, s in ipairs(screws) do
        if not s.removed then
            local dx, dy = x - s.x, y - s.y
            if dx*dx + dy*dy <= s.r*s.r then
                s.removed = true
                removed = removed + 1
                if removed == #screws then
                    state = "open"
                end
                break
            end
        end
    end
end
