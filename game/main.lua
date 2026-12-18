local W, H = 960, 540

local parts = {
    {name="Корпус",      x=300, y=140, w=360, h=300, c={70,74,86}},
    {name="Экран",       x=360, y=190, w=240, h=160, c={15,20,30}},
    {name="Плата",       x=320, y=170, w=320, h=200, c={20,90,40}},
    {name="Аккумулятор", x=330, y=390, w=150, h=30,  c={40,40,120}},
    {name="D-pad",       x=140, y=250, w=100, h=100, c={30,30,35}},
    {name="Кнопки",      x=720, y=250, w=100, h=100, c={30,30,35}},
}
local cursor = 0
local done = false

function love.load()
    love.graphics.setDefaultFilter("nearest", "nearest")
    love.graphics.setBackgroundColor(0.10, 0.11, 0.13)
end

function love.mousepressed(mx, my)
    if done then return end
    local ix, iy = 700, 60 + cursor * 60
    if mx >= ix and mx <= ix + 200 and my >= iy and my <= iy + 45 then
        cursor = cursor + 1
        if cursor >= #parts then done = true end
    end
end

function love.draw()
    -- верстак
    love.graphics.setColor(0.25, 0.20, 0.15)
    love.graphics.rectangle("fill", 0, 380, W, H - 380)

    -- панель деталей
    love.graphics.setColor(1, 1, 1)
    love.graphics.print("Детали:", 700, 25)
    for i = cursor + 1, #parts do
        local p = parts[i]
        local x, y = 700, 60 + (i - 1) * 60
        love.graphics.setColor(0.18, 0.19, 0.23)
        love.graphics.rectangle("fill", x, y, 200, 45)
        love.graphics.setColor(1, 1, 1)
        love.graphics.print(p.name, x + 10, y + 15)
    end

    -- собираемая консоль
    for i = 1, cursor do
        local p = parts[i]
        local r, g, b = p.c[1]/255, p.c[2]/255, p.c[3]/255
        love.graphics.setColor(r, g, b)
        if p.name == "Корпус" then
            love.graphics.rectangle("fill", p.x, p.y, p.w, p.h, 12, 12)
            love.graphics.setColor(0.14, 0.15, 0.18)
            love.graphics.rectangle("fill", p.x+10, p.y+10, p.w-20, p.h-20, 8, 8)
        elseif p.name == "D-pad" or p.name == "Кнопки" then
            love.graphics.circle("fill", p.x + p.w/2, p.y + p.h/2, 30)
            love.graphics.setColor(0.35, 0.35, 0.40)
            love.graphics.rectangle("fill", p.x + p.w/2 - 8, p.y + p.h/2 - 8, 16, 16)
        else
            love.graphics.rectangle("fill", p.x, p.y, p.w, p.h)
        end
    end

    -- HUD
    love.graphics.setColor(1, 1, 1)
    love.graphics.print("Собрано: " .. cursor .. "/" .. #parts, 20, 20)
    love.graphics.print(done and "PortableStation собрана!" or "Нажми на деталь справа", 20, 50)
end
