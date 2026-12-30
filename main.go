package main

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

const gameHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, viewport-fit=cover">
    <title>Дуо-Герои: FPS 3D Арена</title>
    <style>
        * {
            box-sizing: border-box;
            -webkit-tap-highlight-color: transparent;
            user-select: none;
            -webkit-user-select: none;
        }
        html, body {
            margin: 0;
            padding: 0;
            width: 100%;
            height: 100dvh;
            min-height: 100dvh;
            overflow: hidden;
            background: #050814;
            color: #f8fafc;
            font-family: "Inter", system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            touch-action: none;
        }
        #gameCanvas {
            position: fixed;
            inset: 0;
            width: 100%;
            height: 100%;
            display: block;
            background: #060916;
        }
        #dashFx {
            position: fixed;
            inset: 0;
            z-index: 14;
            pointer-events: none;
            opacity: 0;
            transition: opacity 0.12s ease;
            background: radial-gradient(circle at center, transparent 48%, rgba(56, 189, 248, 0.34) 100%);
            box-shadow: inset 0 0 70px rgba(34, 211, 238, 0.55);
        }
        #dashFx.active { opacity: 1; }
        #crosshair {
            position: fixed;
            left: 50%;
            top: 50%;
            width: 30px;
            height: 30px;
            margin-left: -15px;
            margin-top: -15px;
            z-index: 16;
            pointer-events: none;
            border: 2px solid rgba(248, 250, 252, 0.88);
            border-radius: 50%;
            transition: transform 0.1s ease, border-color 0.1s ease;
        }
        #crosshair::after {
            content: '';
            position: absolute;
            left: 50%;
            top: 50%;
            width: 5px;
            height: 5px;
            margin: -2.5px 0 0 -2.5px;
            border-radius: 50%;
            background: #38bdf8;
        }
        #crosshair.locked {
            transform: scale(1.32);
            border-color: #facc15;
            box-shadow: 0 0 12px rgba(250, 204, 21, 0.75);
        }
        #hud {
            position: fixed;
            top: max(8px, env(safe-area-inset-top));
            left: max(10px, env(safe-area-inset-left));
            right: max(10px, env(safe-area-inset-right));
            z-index: 20;
            display: flex;
            align-items: flex-start;
            justify-content: space-between;
            gap: 10px;
            pointer-events: none;
        }
        .player-hud {
            pointer-events: auto;
            width: min(32vw, 270px);
            background: rgba(15, 23, 42, 0.88);
            border: 2px solid rgba(34, 211, 238, 0.85);
            border-radius: 14px;
            padding: 7px 11px;
        }
        .player-hud.p2 { border-color: rgba(251, 146, 60, 0.85); }
        .hud-row {
            display: flex;
            justify-content: space-between;
            align-items: center;
            font-size: 12px;
            font-weight: 800;
            margin-bottom: 4px;
            gap: 8px;
        }
        .bar {
            width: 100%;
            height: 7px;
            background: rgba(2, 6, 23, 0.92);
            border-radius: 999px;
            overflow: hidden;
            margin-bottom: 4px;
        }
        .bar-fill { height: 100%; transition: width 0.12s linear; }
        .hp-fill-p1 { background: linear-gradient(90deg, #06b6d4, #22d3ee); }
        .hp-fill-p2 { background: linear-gradient(90deg, #ea580c, #fb923c); }
        .xp-fill { background: linear-gradient(90deg, #a855f7, #38bdf8); }
        .ult-fill { background: linear-gradient(90deg, #eab308, #fde047); }
        #rightTopHud {
            pointer-events: auto;
            display: flex;
            flex-direction: column;
            align-items: flex-end;
            gap: 6px;
        }
        .wave-badge {
            background: rgba(15, 23, 42, 0.92);
            border: 1.5px solid rgba(250, 204, 21, 0.72);
            color: #fde047;
            border-radius: 999px;
            padding: 4px 14px;
            font-size: 12px;
            font-weight: 900;
            white-space: nowrap;
        }
        .top-btns { display: flex; gap: 6px; }
        .icon-btn {
            min-width: 44px;
            min-height: 44px;
            border-radius: 12px;
            border: 1.5px solid rgba(148, 163, 184, 0.45);
            background: rgba(15, 23, 42, 0.92);
            color: #f8fafc;
            font-size: 16px;
            font-weight: 900;
            cursor: pointer;
            transition: transform 0.08s ease;
        }
        .icon-btn:active { transform: scale(0.92); }
        #radarCanvas {
            position: fixed;
            top: 98px;
            left: max(12px, env(safe-area-inset-left));
            width: 92px;
            height: 92px;
            z-index: 18;
            border-radius: 50%;
            border: 2px solid rgba(56, 189, 248, 0.65);
            background: rgba(2, 6, 23, 0.82);
            pointer-events: none;
        }
        #bossHud {
            position: fixed;
            top: 12px;
            left: 50%;
            transform: translateX(-50%);
            width: min(36vw, 370px);
            z-index: 21;
            display: none;
            background: rgba(15, 23, 42, 0.94);
            border: 2px solid #ef4444;
            border-radius: 12px;
            padding: 5px 10px;
            pointer-events: none;
        }
        #bossName {
            font-size: 11px;
            font-weight: 900;
            color: #fca5a5;
            text-align: center;
            margin-bottom: 3px;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
        }
        #bossHpFill {
            height: 100%;
            background: linear-gradient(90deg, #dc2626, #f59e0b);
            width: 100%;
        }
        #touchLayer {
            position: fixed;
            inset: 0;
            z-index: 15;
            pointer-events: none;
        }
        #lookZone {
            position: fixed;
            top: 76px;
            bottom: 0;
            left: 0;
            right: 0;
            pointer-events: auto;
            touch-action: none;
        }
        .joy-zone {
            position: fixed;
            bottom: max(16px, env(safe-area-inset-bottom));
            left: max(16px, env(safe-area-inset-left));
            width: 144px;
            height: 144px;
            border-radius: 50%;
            background: rgba(15, 23, 42, 0.45);
            border: 2px solid rgba(34, 211, 238, 0.72);
            pointer-events: auto;
            touch-action: none;
            z-index: 17;
        }
        .joy-knob {
            position: absolute;
            left: 50%;
            top: 50%;
            width: 62px;
            height: 62px;
            margin-left: -31px;
            margin-top: -31px;
            border-radius: 50%;
            background: rgba(226, 232, 240, 0.84);
            border: 2px solid #fff;
            pointer-events: none;
            transition: transform 0.04s linear;
        }
        .action-pad {
            position: fixed;
            bottom: max(18px, env(safe-area-inset-bottom));
            right: max(18px, env(safe-area-inset-right));
            display: flex;
            align-items: flex-end;
            gap: 12px;
            pointer-events: auto;
            z-index: 17;
        }
        .act-btn {
            border-radius: 50%;
            border: 2px solid rgba(255, 255, 255, 0.55);
            color: #fff;
            font-weight: 900;
            cursor: pointer;
            display: flex;
            align-items: center;
            justify-content: center;
            text-align: center;
            box-shadow: 0 6px 18px rgba(0, 0, 0, 0.45);
            transition: transform 0.08s ease, box-shadow 0.08s ease, filter 0.08s ease;
            touch-action: none;
        }
        .ult-btn { width: 78px; height: 78px; font-size: 11px; background: rgba(234, 179, 8, 0.92); color: #060913; }
        .dash-btn { width: 86px; height: 86px; font-size: 11px; background: rgba(59, 130, 246, 0.92); }
        .atk-btn { width: 104px; height: 104px; font-size: 13px; background: rgba(239, 68, 68, 0.92); }
        .act-btn.active { transform: scale(0.9); filter: brightness(1.28); box-shadow: 0 0 22px rgba(255, 255, 255, 0.7); }
        .overlay {
            position: fixed;
            inset: 0;
            z-index: 30;
            background: rgba(5, 8, 20, 0.85);
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 12px;
            overflow-y: auto;
        }
        .overlay.hidden { display: none; }
        .panel {
            width: min(96vw, 900px);
            max-height: 94%;
            overflow-y: auto;
            background: rgba(15, 23, 42, 0.97);
            border: 2px solid rgba(56, 189, 248, 0.55);
            border-radius: 20px;
            padding: 14px 18px;
        }
        .title {
            text-align: center;
            font-size: clamp(20px, 3.4vw, 30px);
            font-weight: 900;
            margin: 0 0 10px;
            background: linear-gradient(90deg, #22d3ee, #facc15, #fb923c);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }
        .grid-2 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin-bottom: 10px; }
        .grid-3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
        .card-box {
            background: rgba(30, 41, 59, 0.84);
            border: 1.5px solid rgba(148, 163, 184, 0.32);
            border-radius: 14px;
            padding: 10px;
        }
        .choice-btn {
            min-height: 58px;
            border-radius: 12px;
            border: 2px solid rgba(148, 163, 184, 0.35);
            background: rgba(15, 23, 42, 0.92);
            color: #f8fafc;
            font-weight: 800;
            cursor: pointer;
            padding: 6px;
        }
        .choice-btn.active-p1 { border-color: #22d3ee; background: rgba(6, 182, 212, 0.24); }
        .choice-btn.active-p2 { border-color: #fb923c; background: rgba(234, 88, 12, 0.26); }
        .choice-btn.active-mode { border-color: #facc15; background: rgba(234, 179, 8, 0.22); }
        .room-row { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
        .room-input {
            width: 112px;
            min-height: 46px;
            border-radius: 10px;
            border: 1.5px solid #38bdf8;
            background: #020617;
            color: #fff;
            font-size: 16px;
            font-weight: 900;
            text-align: center;
            text-transform: uppercase;
        }
        .btn-sm {
            min-height: 46px;
            padding: 0 12px;
            border-radius: 12px;
            border: 1.5px solid rgba(148, 163, 184, 0.45);
            background: #1e293b;
            color: #f8fafc;
            font-weight: 800;
            cursor: pointer;
        }
        .btn-p2 {
            border-color: #fb923c;
            background: rgba(234, 88, 12, 0.24);
            color: #fed7aa;
        }
        .friend-card {
            margin-top: 8px;
            padding: 8px 12px;
            border-radius: 12px;
            border: 1.5px dashed rgba(148, 163, 184, 0.4);
            background: rgba(2, 6, 23, 0.65);
            font-size: 12px;
            font-weight: 800;
            color: #94a3b8;
        }
        .friend-card.online {
            border-style: solid;
            border-color: #fb923c;
            color: #fed7aa;
            background: rgba(234, 88, 12, 0.16);
        }
        .lobby-banner {
            margin-top: 10px;
            padding: 12px 14px;
            border-radius: 14px;
            border: 2px solid rgba(56, 189, 248, 0.7);
            background: rgba(2, 6, 23, 0.85);
            display: none;
            flex-direction: column;
            gap: 8px;
        }
        .lobby-banner.active { display: flex; }
        .lobby-top {
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            justify-content: space-between;
            gap: 8px;
        }
        .lobby-code {
            font-size: 13px;
            font-weight: 900;
            color: #38bdf8;
        }
        .lobby-role {
            font-size: 11px;
            font-weight: 900;
            padding: 3px 10px;
            border-radius: 999px;
            background: rgba(34, 211, 238, 0.16);
            border: 1px solid rgba(34, 211, 238, 0.5);
            color: #bae6fd;
        }
        .lobby-role.guest {
            background: rgba(251, 146, 60, 0.18);
            border-color: rgba(251, 146, 60, 0.65);
            color: #fed7aa;
        }
        .lobby-players {
            display: grid;
            grid-template-columns: repeat(2, minmax(0, 1fr));
            gap: 8px;
        }
        .lobby-slot {
            padding: 8px 10px;
            border-radius: 10px;
            background: rgba(30, 41, 59, 0.88);
            border: 1px solid rgba(148, 163, 184, 0.3);
            font-size: 12px;
            font-weight: 800;
        }
        .lobby-wait {
            font-size: 12px;
            font-weight: 800;
            color: #fde047;
            text-align: center;
        }
        .start-btn {
            width: 100%;
            min-height: 62px;
            margin-top: 8px;
            border-radius: 16px;
            border: 2px solid #fef08a;
            background: linear-gradient(90deg, #06b6d4, #22c55e, #f59e0b);
            color: #060913;
            font-size: 22px;
            font-weight: 900;
            cursor: pointer;
        }
        #upgradeLayer {
            position: fixed;
            inset: 0;
            z-index: 25;
            display: none;
            pointer-events: none;
            padding: 84px 14px 18px;
            gap: 12px;
        }
        .upg-col {
            flex: 1;
            display: flex;
            flex-direction: column;
            gap: 8px;
            pointer-events: auto;
            background: rgba(15, 23, 42, 0.94);
            border: 2px solid #22d3ee;
            border-radius: 16px;
            padding: 10px;
            overflow-y: auto;
        }
        .upg-col.p2 { border-color: #fb923c; }
        .upg-card {
            min-height: 64px;
            border-radius: 12px;
            border: 1.5px solid rgba(255, 255, 255, 0.22);
            background: rgba(30, 41, 59, 0.95);
            color: #f8fafc;
            text-align: left;
            padding: 8px 12px;
            cursor: pointer;
        }
        #portraitGuard {
            position: fixed;
            top: max(68px, calc(env(safe-area-inset-top) + 60px));
            left: 50%;
            transform: translateX(-50%);
            z-index: 24;
            background: rgba(15, 23, 42, 0.9);
            border: 1px solid rgba(56, 189, 248, 0.45);
            border-radius: 999px;
            display: none;
            flex-direction: row;
            align-items: center;
            justify-content: center;
            gap: 8px;
            padding: 4px 12px;
            font-size: 11px;
            color: #cbd5e1;
            white-space: nowrap;
        }
        @media (orientation: portrait) {
            body:not(.allow-portrait) #portraitGuard { display: flex; }
        }
        @media (max-width: 720px) {
            .player-hud { width: min(44vw, 190px); padding: 5px 8px; border-radius: 10px; }
            .hud-row { font-size: 10px; margin-bottom: 2px; }
            .bar { height: 5px; margin-bottom: 2px; }
            .wave-badge { font-size: 10px; padding: 3px 10px; }
            .icon-btn { min-width: 36px; min-height: 36px; font-size: 13px; border-radius: 10px; }
            #radarCanvas { top: 82px; left: 8px; width: 68px; height: 68px; }
            #bossHud { top: 64px; width: min(68vw, 270px); padding: 4px 8px; }
            .joy-zone { bottom: max(14px, env(safe-area-inset-bottom)); left: max(10px, env(safe-area-inset-left)); width: 114px; height: 114px; }
            .joy-knob { width: 48px; height: 48px; margin-left: -24px; margin-top: -24px; }
            .action-pad { bottom: max(14px, env(safe-area-inset-bottom)); right: max(10px, env(safe-area-inset-right)); gap: 7px; }
            .ult-btn { width: 60px; height: 60px; font-size: 9px; }
            .dash-btn { width: 66px; height: 66px; font-size: 9px; }
            .atk-btn { width: 82px; height: 82px; font-size: 11px; }
            .grid-2 { grid-template-columns: 1fr; }
        }
        #errorBox {
            position: fixed;
            inset: 12px;
            z-index: 60;
            display: none;
            background: rgba(69, 10, 10, 0.96);
            border: 2px solid #f87171;
            border-radius: 16px;
            padding: 16px;
            color: #fecaca;
            overflow: auto;
        }
    </style>
    <script src="https://unpkg.com/peerjs@1.5.4/dist/peerjs.min.js"></script>
</head>
<body>
    <canvas id="gameCanvas"></canvas>
    <div id="dashFx"></div>
    <div id="crosshair"></div>
    <canvas id="radarCanvas" width="92" height="92"></canvas>

    <div id="hud">
        <div style="display:flex;gap:8px;align-items:flex-start;">
            <div class="player-hud p1">
                <div class="hud-row">
                    <span id="p1Label">И1 · УР.1</span>
                    <span id="p1Gold">🪙 0</span>
                </div>
                <div class="bar"><div id="p1HpBar" class="bar-fill hp-fill-p1" style="width:100%"></div></div>
                <div class="bar"><div id="p1XpBar" class="bar-fill xp-fill" style="width:0%"></div></div>
                <div class="bar" style="margin:0;height:6px;"><div id="p1UltBar" class="bar-fill ult-fill" style="width:0%"></div></div>
            </div>

            <div class="player-hud p2" id="p2Hud" style="display:none;">
                <div class="hud-row">
                    <span id="p2Label">И2 · УР.1</span>
                    <span id="p2Gold">🪙 0</span>
                </div>
                <div class="bar"><div id="p2HpBar" class="bar-fill hp-fill-p2" style="width:100%"></div></div>
                <div class="bar"><div id="p2XpBar" class="bar-fill xp-fill" style="width:0%"></div></div>
                <div class="bar" style="margin:0;height:6px;"><div id="p2UltBar" class="bar-fill ult-fill" style="width:0%"></div></div>
            </div>
        </div>

        <div id="rightTopHud">
            <div class="wave-badge" id="waveBadge">ВОЛНА 1</div>
            <div class="top-btns">
                <button class="icon-btn" id="fsBtn" title="Полный экран">⛶</button>
                <button class="icon-btn" id="muteBtn" title="Звук">🔊</button>
                <button class="icon-btn" id="pauseBtn" title="Пауза">⏸</button>
                <button class="icon-btn" id="menuTopBtn" title="В меню">🏠</button>
            </div>
        </div>
    </div>

    <div id="bossHud">
        <div id="bossName">БОСС</div>
        <div class="bar" style="margin:0;height:11px;"><div id="bossHpFill"></div></div>
    </div>

    <div id="touchLayer">
        <div id="lookZone"></div>
        <div id="joyP1" class="joy-zone"><div class="joy-knob" id="knobP1"></div></div>
        <div class="action-pad">
            <button id="ultP1" class="act-btn ult-btn">УЛЬТА</button>
            <button id="dashP1" class="act-btn dash-btn">РЫВОК</button>
            <button id="atkP1" class="act-btn atk-btn">АТАКА</button>
        </div>
    </div>

    <div id="upgradeLayer">
        <div id="upgColP1" class="upg-col p1" style="display:none;"></div>
        <div id="upgColP2" class="upg-col p2" style="display:none;"></div>
    </div>

    <div id="menuOverlay" class="overlay">
        <div class="panel">
            <h1 class="title">ДУО-ГЕРОИ: FPS 3D АРЕНА</h1>

            <div class="grid-2">
                <div class="card-box">
                    <div style="font-size:12px;font-weight:800;color:#94a3b8;margin-bottom:6px;">РЕЖИМ ИГРЫ</div>
                    <div class="grid-2" style="margin:0;">
                        <button id="modeCoop" type="button" class="choice-btn active-mode">🛡️ Кооператив<br><span style="font-size:11px;font-weight:600;">Волны + 3D-Боссы + Гусь</span></button>
                        <button id="modeDuel" type="button" class="choice-btn">⚔️ Дуэль 1v1<br><span style="font-size:11px;font-weight:600;">До 5 побед</span></button>
                    </div>
                </div>

                <div class="card-box">
                    <div style="font-size:12px;font-weight:800;color:#94a3b8;margin-bottom:6px;">КОМНАТА ПО КОДУ (BROADCASTCHANNEL)</div>
                    <div class="room-row">
                        <input id="roomCodeInput" class="room-input" maxlength="6" placeholder="КОД">
                        <button id="createRoomBtn" type="button" class="btn-sm">Создать</button>
                        <button id="joinRoomBtn" type="button" class="btn-sm">Войти</button>
                        <button id="p2JoinBtn" type="button" class="btn-sm btn-p2">Вход Игрок 2</button>
                    </div>
                    <div style="display:flex;align-items:center;gap:8px;margin-top:6px;">
                        <span style="font-size:11px;color:#cbd5e1;">Чувствительность:</span>
                        <input id="sensSlider" type="range" min="0.4" max="2.4" step="0.1" value="1.2" style="flex:1;">
                        <span id="sensVal" style="font-size:11px;font-weight:900;color:#38bdf8;">1.2x</span>
                    </div>
                    <div id="friendCard" class="friend-card">Игрок 2: не в сети (можно играть соло)</div>
                </div>
            </div>

            <div class="card-box" style="margin-bottom:8px;">
                <div style="font-size:12px;font-weight:800;color:#22d3ee;margin-bottom:6px;">
                    КЛАСС ИГРОКА 1 (WASD/Стрелки — бег, Q/E или свайп/мышь — обзор, F — атака, G — рывок, R — ульта)
                </div>
                <div class="grid-3" id="clsP1">
                    <button type="button" class="choice-btn active-p1" data-cls="warrior">🛡️ Воин · Меч</button>
                    <button type="button" class="choice-btn" data-cls="mage">🔥 Маг · Посох</button>
                    <button type="button" class="choice-btn" data-cls="archer">🏹 Лучник · Лук</button>
                </div>
            </div>

            <div class="card-box" id="p2ClsBox" style="margin-bottom:8px;display:none;">
                <div style="font-size:12px;font-weight:800;color:#fb923c;margin-bottom:6px;">
                    КЛАСС ИГРОКА 2 (локальный вход / напарник)
                </div>
                <div class="grid-3" id="clsP2">
                    <button type="button" class="choice-btn" data-cls="warrior">🛡️ Воин · Меч</button>
                    <button type="button" class="choice-btn active-p2" data-cls="mage">🔥 Маг · Посох</button>
                    <button type="button" class="choice-btn" data-cls="archer">🏹 Лучник · Лук</button>
                </div>
            </div>

            <div class="card-box" style="margin-bottom:8px;">
                <div style="font-size:12px;font-weight:800;color:#facc15;margin-bottom:6px;">
                    КАРТА (24×24 АРЕНА)
                </div>
                <div class="grid-3" id="mapSelector">
                    <button type="button" class="choice-btn active-mode" data-map="muhasransk">🌾 мухасранск</button>
                    <button type="button" class="choice-btn" data-map="motobratya">🏍️ мотобратья</button>
                    <button type="button" class="choice-btn" data-map="gorod_ebeney">🏙️ город ебеней</button>
                </div>
            </div>

            <div id="lobbyBanner" class="lobby-banner">
                <div class="lobby-top">
                    <span class="lobby-code" id="lobbyCodeText">КОМНАТА: —</span>
                    <span class="lobby-role" id="lobbyRoleText">РОЛЬ</span>
                    <button id="leaveRoomBtn" type="button" class="btn-sm" style="min-height:34px;padding:0 10px;font-size:11px;">Выйти</button>
                </div>
                <div class="lobby-players">
                    <div class="lobby-slot" id="lobbyHostSlot" style="border-color:#22d3ee;">Игрок 1 (Хост): ожидание...</div>
                    <div class="lobby-slot" id="lobbyGuestSlot" style="border-color:#fb923c;">Игрок 2: не в комнате</div>
                </div>
                <div class="lobby-wait" id="lobbyWaitText">Ожидание запуска хостом...</div>
            </div>

            <button id="startBtn" type="button" class="start-btn">▶ СТАРТ</button>
        </div>
    </div>

    <div id="pauseOverlay" class="overlay hidden">
        <div class="panel" style="max-width:420px;text-align:center;">
            <h2 class="title">⏸ ПАУЗА</h2>
            <div style="display:flex;flex-direction:column;gap:10px;">
                <button id="resumeBtn" type="button" class="start-btn" style="margin:0;">▶ ПРОДОЛЖИТЬ</button>
                <button id="restartPauseBtn" type="button" class="choice-btn">🔄 ЗАНОВО</button>
                <button id="menuPauseBtn" type="button" class="choice-btn">🏠 В МЕНЮ</button>
            </div>
        </div>
    </div>

    <div id="endOverlay" class="overlay hidden">
        <div class="panel" style="max-width:560px;text-align:center;">
            <h2 class="title" id="endTitle">ИТОГИ БОЯ</h2>
            <div id="endStats" class="grid-2" style="text-align:left;"></div>
            <div class="grid-2">
                <button id="rematchBtn" type="button" class="start-btn" style="margin:0;font-size:18px;">🔄 РЕВАНШ</button>
                <button id="endMenuBtn" type="button" class="choice-btn">🏠 В МЕНЮ</button>
            </div>
        </div>
    </div>

    <div id="portraitGuard">
        <span>↻ Удобнее горизонтально</span>
        <button id="allowPortraitBtn" type="button" class="btn-sm" style="min-height:24px;padding:0 8px;font-size:10px;border-radius:999px;">ОК</button>
    </div>

    <div id="errorBox">
        <div style="font-weight:900;font-size:16px;margin-bottom:6px;">⚠️ Ошибка выполнения</div>
        <pre id="errorText" style="margin:0;white-space:pre-wrap;font-size:12px;"></pre>
    </div>

    <script>
    window.addEventListener('DOMContentLoaded', () => {
        'use strict';

        function showError(err) {
            const box = document.getElementById('errorBox');
            const pre = document.getElementById('errorText');
            if (box && pre) {
                pre.textContent = (err && (err.stack || err.message)) || String(err);
                box.style.display = 'block';
            }
        }
        window.addEventListener('error', (e) => showError(e.error || e.message));
        window.addEventListener('unhandledrejection', (e) => showError(e.reason));

        try {
            const CLASS_NAMES = { warrior: 'Воин', mage: 'Маг', archer: 'Лучник' };
            const CLASS_BASE = {
                warrior: { color: '#22d3ee', hp: 320, spd: 3.8, dmg: 38, cd: 0.42, range: 3.4, proj: 0 },
                mage:    { color: '#c084fc', hp: 240, spd: 3.6, dmg: 34, cd: 0.52, range: 14.0, proj: 1 },
                archer:  { color: '#4ade80', hp: 260, spd: 4.1, dmg: 28, cd: 0.34, range: 15.0, proj: 1 }
            };
            const UPGRADES = [
                { id: 'dmg', title: '⚔️ Урон', desc: '+22% к урону' },
                { id: 'aspd', title: '⚡ Скорость атаки', desc: '+18% к темпу' },
                { id: 'hp', title: '❤️ Макс. HP', desc: '+65 HP и лечение' },
                { id: 'spd', title: '👟 Скорость бега', desc: '+14% к скорости' },
                { id: 'lifesteal', title: '🩸 Вампиризм', desc: '+4% лечения от урона' },
                { id: 'multi', title: '🔱 Мульти / Радиус', desc: '+1 снаряд или радиус' },
                { id: 'critChance', title: '🎯 Крит. шанс', desc: '+12% шанса крита' },
                { id: 'critMult', title: '💥 Сила крита', desc: '+0.35x к криту' },
                { id: 'armor', title: '🛡️ Броня', desc: '-12% входящего урона' },
                { id: 'regen', title: '💚 Реген HP', desc: '+3.5 HP/сек' },
                { id: 'magnet', title: '🧲 Магнит', desc: '+45% радиус подбора' },
                { id: 'dashCd', title: '💨 Кулдаун рывка', desc: '-20% перезарядки рывка' },
                { id: 'thorns', title: '🌵 Шипы', desc: '35% отражения урона' }
            ];
            const BOSS_ROSTER = [
                { key: 'donkey', name: 'БОСС ИШАК', color: '#8b7355', accent: '#fbbf24' },
                { key: 'cow', name: 'БОСС КОРОВА', color: '#e2e8f0', accent: '#1e293b' },
                { key: 'ram', name: 'БОСС БАРАН', color: '#d6d3d1', accent: '#92400e' },
                { key: 'sheep', name: 'БОСС ОВЦА', color: '#f8fafc', accent: '#f472b6' },
                { key: 'camel', name: 'БОСС ВЕРБЛЮД', color: '#c29b61', accent: '#78350f' },
                { key: 'monkey', name: 'БОСС ОБЕЗЬЯНА', color: '#7c4d2b', accent: '#facc15' },
                { key: 'goat', name: 'БОСС КОЗЁЛ', color: '#334155', accent: '#ef4444' },
                { key: 'horse', name: 'БОСС КОНЬ', color: '#451a03', accent: '#38bdf8' }
            ];
            const FINAL_BOSS_GOOSE = { name: 'ГУСЬ В СОМБРЕРО «ЭЛЬ ГУСО»', color: '#f8fafc', accent: '#facc15' };
            const MOB_KINDS = [
                { key: 'goblin', color: '#22c55e', accent: '#14532d' },
                { key: 'slime', color: '#38bdf8', accent: '#0369a1' },
                { key: 'skeleton', color: '#e2e8f0', accent: '#475569' },
                { key: 'fiend', color: '#f43f5e', accent: '#881337' }
            ];

            const Sound = {
                ctx: null,
                muted: false,
                init() {
                    if (this.muted) return;
                    const AudioCtx = window.AudioContext || window.webkitAudioContext;
                    if (!AudioCtx) return;
                    if (!this.ctx) {
                        try { this.ctx = new AudioCtx(); } catch (_) {}
                    }
                    if (this.ctx && this.ctx.state === 'suspended') {
                        this.ctx.resume().catch(() => {});
                    }
                },
                tone(freq, dur, type = 'sine', gainVal = 0.05, endFreq = null) {
                    if (this.muted || !this.ctx) return;
                    try {
                        const now = this.ctx.currentTime;
                        const osc = this.ctx.createOscillator();
                        const gain = this.ctx.createGain();
                        osc.type = type;
                        osc.frequency.setValueAtTime(freq, now);
                        if (endFreq) osc.frequency.exponentialRampToValueAtTime(Math.max(20, endFreq), now + dur);
                        gain.gain.setValueAtTime(gainVal, now);
                        gain.gain.exponentialRampToValueAtTime(0.0001, now + dur);
                        osc.connect(gain);
                        gain.connect(this.ctx.destination);
                        osc.start(now);
                        osc.stop(now + dur);
                    } catch (_) {}
                },
                shot(cls) {
                    if (cls === 'warrior') this.tone(220, 0.1, 'sawtooth', 0.04, 90);
                    else if (cls === 'mage') this.tone(540, 0.12, 'triangle', 0.04, 240);
                    else this.tone(760, 0.08, 'square', 0.03, 380);
                },
                ult() { this.tone(180, 0.35, 'sawtooth', 0.06, 620); },
                hit(isCrit) { this.tone(isCrit ? 920 : 320, 0.07, 'triangle', 0.04, 140); },
                pickup(isGold) { this.tone(isGold ? 880 : 620, 0.09, 'sine', 0.04, isGold ? 1240 : 820); },
                bossRoar() { this.tone(130, 0.35, 'sawtooth', 0.06, 55); },
                gunshot() { this.tone(160, 0.16, 'square', 0.06, 40); },
                kochBratan() { this.tone(420, 0.18, 'triangle', 0.05, 580); }
            };

            const MAP_SIZE = 24;
            function buildGrid(style) {
                const g = Array.from({ length: MAP_SIZE }, (_, y) =>
                    Array.from({ length: MAP_SIZE }, (_, x) => (x === 0 || y === 0 || x === MAP_SIZE - 1 || y === MAP_SIZE - 1 ? 1 : 0))
                );
                if (style === 'muhasransk') {
                    [[3,3],[4,3],[19,3],[20,3],[3,20],[4,20],[19,20],[20,20],[8,5],[15,5],[8,18],[15,18],[11,7],[12,7],[11,16],[12,16]]
                        .forEach(([x,y]) => { g[y][x] = 2; });
                } else if (style === 'motobratya') {
                    [5,6,17,18].forEach((x) => { g[3][x] = 2; g[20][x] = 2; });
                    [9,10,13,14].forEach((x) => { g[6][x] = 2; g[17][x] = 2; });
                    [11,12].forEach((y) => { g[y][6] = 2; g[y][17] = 2; });
                } else {
                    [[3,3],[4,3],[5,3],[3,4],[3,5],[20,3],[19,3],[18,3],[20,4],[20,5],[3,20],[4,20],[5,20],[3,19],[3,18],[20,20],[19,20],[18,20],[20,19],[20,18]]
                        .forEach(([x,y]) => { g[y][x] = 1; });
                    [[6,6],[7,6],[6,7],[17,6],[16,6],[17,7],[6,17],[7,17],[6,16],[17,17],[16,17],[17,16]]
                        .forEach(([x,y]) => { g[y][x] = 2; });
                }
                return g;
            }
            const MAPS = {
                muhasransk: {
                    name: 'мухасранск', wallColor: [148, 118, 88], pillarColor: [112, 76, 52],
                    accentColor: 'rgba(234, 179, 8, 0.22)', ceilTop: '#1e1b2e', ceilBot: '#4a3f55',
                    floorTop: '#4d462e', floorBot: '#1f2416',
                    p1Spawn: [5.5, 12.0, 0], p2Spawn: [18.5, 12.0, Math.PI],
                    duelP1: [4.0, 12.0, 0], duelP2: [20.0, 12.0, Math.PI],
                    enemySpawns: [[2,2],[21,2],[2,21],[21,21],[12,2],[12,21],[2,12],[21,12]],
                    grid: buildGrid('muhasransk')
                },
                motobratya: {
                    name: 'мотобратья', wallColor: [75, 85, 99], pillarColor: [249, 115, 22],
                    accentColor: 'rgba(251, 146, 60, 0.32)', ceilTop: '#05070e', ceilBot: '#1f2937',
                    floorTop: '#262a33', floorBot: '#090b10',
                    p1Spawn: [5.5, 12.0, 0], p2Spawn: [18.5, 12.0, Math.PI],
                    duelP1: [3.5, 12.0, 0], duelP2: [20.5, 12.0, Math.PI],
                    enemySpawns: [[2,2],[21,2],[2,21],[21,21],[12,2],[12,21],[2,12],[21,12]],
                    grid: buildGrid('motobratya')
                },
                gorod_ebeney: {
                    name: 'город ебеней', wallColor: [71, 85, 105], pillarColor: [56, 189, 248],
                    accentColor: 'rgba(148, 163, 184, 0.25)', ceilTop: '#020617', ceilBot: '#1e293b',
                    floorTop: '#1e293b', floorBot: '#020617',
                    p1Spawn: [5.5, 12.0, 0], p2Spawn: [18.5, 12.0, Math.PI],
                    duelP1: [4.0, 12.0, 0], duelP2: [20.0, 12.0, Math.PI],
                    enemySpawns: [[2,2],[21,2],[2,21],[21,21],[12,2],[12,21],[2,12],[21,12]],
                    grid: buildGrid('gorod_ebeney')
                }
            };
            let currentMapKey = 'muhasransk';
            let currentMap = MAPS[currentMapKey];
            let WORLD_MAP = currentMap.grid;

            const LIMITS = { projectiles: 60, particles: 80, texts: 25, pickups: 80 };
            const Z_NEAR = 0.35;
            const RAY_STEP = 4;

            const canvas = document.getElementById('gameCanvas');
            const ctx = canvas.getContext('2d');
            const radarCanvas = document.getElementById('radarCanvas');
            const rctx = radarCanvas.getContext('2d');
            let width = window.innerWidth, height = window.innerHeight;

            function resizeCanvas() {
                width = window.innerWidth; height = window.innerHeight;
                const dpr = Math.min(window.devicePixelRatio || 1, 2);
                canvas.width = Math.round(width * dpr); canvas.height = Math.round(height * dpr);
                ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
            }
            window.addEventListener('resize', resizeCanvas);
            resizeCanvas();

            let mode = 'coop', state = 'menu';
            let selectedCls = { p1: 'warrior', p2: 'mage' };
            let friendOnline = false, localP2Joined = false, lookSensitivity = 1.2;
            let roomCode = '', isHost = false, remoteCls = null, remoteHostCls = null;
            const clientId = Math.random().toString(36).substring(2, 8);
            let channel = null, ws = null, peer = null, peerConns = [], presenceTimer = null, lastNetSend = 0;

            let players = [], enemies = [], projectiles = [], particles = [], pickups = [], texts = [];
            let dashAfterimages = [], ultRings = [], slashArcs = [];
            let wave = 1, enemiesToSpawn = 0, spawnTimer = 0, duelScore = { p1: 0, p2: 0 };
            let cameraShake = 0, fovKick = 0, lastFrameTime = performance.now();
            const keys = {};

            function hasP2() { return friendOnline || localP2Joined; }
            function pushLimited(arr, item, max) { if (arr.length >= max) arr.shift(); arr.push(item); }
            function addText(x, y, text, color, size = 16) { pushLimited(texts, { x, y, text, color, size, life: 0.85, maxLife: 0.85 }, LIMITS.texts); }
            function addParticles(x, y, color, count = 6) {
                for (let i = 0; i < count; i++) {
                    const a = Math.random() * Math.PI * 2, sp = 1.5 + Math.random() * 3.5;
                    pushLimited(particles, { x, y, vx: Math.cos(a) * sp, vy: Math.sin(a) * sp, color, life: 0.35 + Math.random() * 0.25 }, LIMITS.particles);
                }
            }
            function isBlocked(x, y, r = 0.25) {
                const pts = [[x - r, y - r], [x + r, y - r], [x - r, y + r], [x + r, y + r]];
                for (let i = 0; i < pts.length; i++) {
                    const tx = Math.floor(pts[i][0]), ty = Math.floor(pts[i][1]);
                    if (tx < 0 || ty < 0 || tx >= MAP_SIZE || ty >= MAP_SIZE || WORLD_MAP[ty][tx] !== 0) return true;
                }
                return false;
            }
            function createPlayer(id, cls, x, y, angle) {
                const b = CLASS_BASE[cls];
                return {
                    id, cls, x, y, angle, radius: 0.34,
                    hp: b.hp, maxHp: b.hp, spd: b.spd, dmg: b.dmg, cdBase: b.cd, range: b.range,
                    multi: b.proj || 0, critChance: 0.1, critMult: 1.6, armor: 0, regen: 0,
                    lifesteal: 0, magnet: 2.2, dashCdBase: 1.6, thorns: 0,
                    atkTimer: 0, dashTimer: 0, dashCd: 0, invulnTimer: 0,
                    ultCharge: 100, weaponRecoil: 0, weaponSwing: 0, walkBob: 0, flashTimer: 0,
                    level: 1, xp: 0, xpNext: 60, gold: 0, kills: 0, totalDmg: 0,
                    pendingUpgrades: 0, upgradeChoices: [],
                    moveX: 0, moveY: 0, atkHeld: false, dashPressed: false, ultPressed: false
                };
            }

            function reset(keepState = false) {
                currentMap = MAPS[currentMapKey] || MAPS.muhasransk;
                WORLD_MAP = currentMap.grid;
                enemies = []; projectiles = []; particles = []; pickups = []; texts = [];
                dashAfterimages = []; ultRings = []; slashArcs = [];
                wave = 1; enemiesToSpawn = 0; spawnTimer = 0; duelScore = { p1: 0, p2: 0 };
                cameraShake = 0; fovKick = 0;
                const s1 = currentMap.p1Spawn, s2 = currentMap.p2Spawn;
                players = [createPlayer(1, selectedCls.p1, s1[0], s1[1], s1[2])];
                if (hasP2() || mode === 'duel') {
                    players.push(createPlayer(2, selectedCls.p2, s2[0], s2[1], s2[2]));
                }
                document.getElementById('knobP1').style.transform = 'translate(0px, 0px)';
                document.getElementById('dashFx').classList.remove('active');
                document.getElementById('upgradeLayer').style.display = 'none';
                if (!keepState) {
                    enemies.push({
                        type: 'boss', isFinal: true, key: 'goose_sombrero', name: FINAL_BOSS_GOOSE.name,
                        color: '#f8fafc', accent: '#facc15', x: 13.5, y: 12.0,
                        radius: 0.82, hp: 1000, maxHp: 1000, dmg: 30, speed: 0, xp: 0, gold: 0, hitCd: 0, hitFlash: 0
                    });
                }
            }

            function updateFriendCard() {
                const card = document.getElementById('friendCard');
                const p2Hud = document.getElementById('p2Hud');
                const p2Box = document.getElementById('p2ClsBox');
                const p2Btn = document.getElementById('p2JoinBtn');
                const active = hasP2() || mode === 'duel';
                if (friendOnline) {
                    card.className = 'friend-card online';
                    card.textContent = ` + "`" + `Игрок 2: В сети (комната) · Класс: ${CLASS_NAMES[selectedCls.p2] || 'Маг'}` + "`" + `;
                } else if (localP2Joined) {
                    card.className = 'friend-card online';
                    card.textContent = ` + "`" + `Игрок 2: Вошёл локально · Класс: ${CLASS_NAMES[selectedCls.p2] || 'Маг'}` + "`" + `;
                } else {
                    card.className = 'friend-card';
                    card.textContent = mode === 'duel'
                        ? 'Дуэль 1v1: Игрок 2 активен (можно нажать «Вход Игрок 2» для выбора класса)'
                        : 'Игрок 2: не в сети (можно играть соло или нажать «Вход Игрок 2»)';
                }
                p2Hud.style.display = active ? 'block' : 'none';
                p2Box.style.display = active ? 'block' : 'none';
                p2Btn.textContent = localP2Joined ? 'Выйти И2' : 'Вход Игрок 2';
            }

            function updateLobbyUI() {
                const banner = document.getElementById('lobbyBanner');
                const startBtn = document.getElementById('startBtn');
                if (!roomCode) {
                    banner.classList.remove('active');
                    startBtn.textContent = '▶ СТАРТ';
                    startBtn.disabled = false;
                    return;
                }
                banner.classList.add('active');
                document.getElementById('lobbyCodeText').textContent = ` + "`" + `КОМНАТА: ${roomCode}` + "`" + `;
                const roleEl = document.getElementById('lobbyRoleText');
                if (isHost) {
                    roleEl.textContent = 'ВЫ: ХОСТ (ИГРОК 1)';
                    roleEl.className = 'lobby-role';
                    startBtn.textContent = '▶ ЗАПУСТИТЬ ИГРУ ДЛЯ ВСЕХ';
                    startBtn.disabled = false;
                    document.getElementById('lobbyHostSlot').textContent = ` + "`" + `Игрок 1 (Вы · Хост) · ${CLASS_NAMES[selectedCls.p1]}` + "`" + `;
                    document.getElementById('lobbyGuestSlot').textContent = friendOnline
                        ? ` + "`" + `Игрок 2 (В комнате) · ${CLASS_NAMES[remoteCls || selectedCls.p2]}` + "`" + `
                        : 'Игрок 2: ожидание входа...';
                    document.getElementById('lobbyWaitText').textContent = friendOnline
                        ? 'Напарник в комнате! Нажмите «Запустить игру для всех».'
                        : 'Поделитесь кодом комнаты со 2-м игроком или запускайте соло.';
                } else {
                    roleEl.textContent = 'ВЫ: ИГРОК 2 (В КОМНАТЕ)';
                    roleEl.className = 'lobby-role guest';
                    startBtn.textContent = '⏳ ОЖИДАНИЕ ЗАПУСКА ХОСТОМ...';
                    startBtn.disabled = true;
                    document.getElementById('lobbyHostSlot').textContent = ` + "`" + `Игрок 1 (Хост) · ${CLASS_NAMES[remoteHostCls || selectedCls.p1]}` + "`" + `;
                    document.getElementById('lobbyGuestSlot').textContent = ` + "`" + `Игрок 2 (Вы в комнате) · ${CLASS_NAMES[selectedCls.p2]}` + "`" + `;
                    document.getElementById('lobbyWaitText').textContent = 'Вы в комнате. Как только хост нажмёт старт, игра запустится у вас автоматически.';
                }
            }

            function sendRoomMsg(payload) {
                const msg = Object.assign({ sender: clientId, room: roomCode, role: isHost ? 'host' : 'guest' }, payload);
                if (ws && ws.readyState === WebSocket.OPEN) {
                    try { ws.send(JSON.stringify(msg)); } catch (_) {}
                }
                if (peerConns && peerConns.length) {
                    peerConns.forEach((c) => {
                        if (c && c.open) {
                            try { c.send(msg); } catch (_) {}
                        }
                    });
                }
                if (channel) {
                    try { channel.postMessage(msg); } catch (_) {}
                }
            }

            function handleRoomMessage(msg) {
                if (!msg || msg.sender === clientId) return;
                if (msg.type === 'hello' || msg.type === 'welcome' || msg.type === 'presence') {
                    friendOnline = true;
                    if (msg.role === 'guest' || msg.type === 'hello') {
                        remoteCls = msg.cls || remoteCls || 'mage';
                        selectedCls.p2 = remoteCls;
                        if (isHost && msg.type === 'hello') {
                            sendRoomMsg({ type: 'welcome', cls: selectedCls.p1, mode, mapKey: currentMapKey });
                        }
                    }
                    if (msg.role === 'host' || msg.type === 'welcome') {
                        remoteHostCls = msg.cls || remoteHostCls || 'warrior';
                        if (!isHost) {
                            if (msg.mode) mode = msg.mode;
                            if (msg.mapKey && MAPS[msg.mapKey]) currentMapKey = msg.mapKey;
                        }
                    }
                    updateFriendCard();
                    updateLobbyUI();
                } else if (msg.type === 'cls') {
                    friendOnline = true;
                    if (msg.role === 'guest') {
                        remoteCls = msg.cls;
                        selectedCls.p2 = msg.cls;
                    } else {
                        remoteHostCls = msg.cls;
                    }
                    updateFriendCard();
                    updateLobbyUI();
                } else if (msg.type === 'leave') {
                    friendOnline = false;
                    updateFriendCard();
                    updateLobbyUI();
                } else if (msg.type === 'start_game') {
                    launchMatchFromConfig(msg);
                } else if (msg.type === 'state' && players[1]) {
                    const p2 = players[1];
                    p2.x = msg.x; p2.y = msg.y; p2.angle = msg.angle; p2.hp = msg.hp; p2.maxHp = msg.maxHp; p2.level = msg.level; p2.gold = msg.gold;
                }
            }

            function leaveRoom() {
                clearInterval(presenceTimer);
                presenceTimer = null;
                sendRoomMsg({ type: 'leave' });
                if (ws) { try { ws.close(); } catch (_) {} ws = null; }
                if (peerConns) { peerConns.forEach((c) => { try { c.close(); } catch (_) {} }); peerConns = []; }
                if (peer) { try { peer.destroy(); } catch (_) {} peer = null; }
                if (channel) { try { channel.close(); } catch (_) {} channel = null; }
                roomCode = '';
                isHost = false;
                friendOnline = false;
                remoteCls = null;
                remoteHostCls = null;
                updateFriendCard();
                updateLobbyUI();
            }

            function connectRoom(code, isCreate = false) {
                const clean = (code || '').trim().toUpperCase().slice(0, 6) || Math.random().toString(36).substring(2, 8).toUpperCase();
                document.getElementById('roomCodeInput').value = clean;
                roomCode = clean;
                isHost = Boolean(isCreate);
                friendOnline = false;
                remoteCls = null;
                remoteHostCls = null;
                clearInterval(presenceTimer);
                if (ws) { try { ws.close(); } catch (_) {} ws = null; }
                if (channel) { try { channel.close(); } catch (_) {} channel = null; }

                try {
                    if (typeof BroadcastChannel !== 'undefined') {
                        channel = new BroadcastChannel('duo_heroes_fps_3d_' + clean);
                        channel.onmessage = (ev) => handleRoomMessage(ev.data);
                    }
                } catch (_) {}

                try {
                    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
                    ws = new WebSocket(` + "`" + `${proto}//${location.host}/ws?room=${encodeURIComponent(clean)}&role=${isHost ? 'host' : 'guest'}` + "`" + `);
                    ws.onopen = () => {
                        sendRoomMsg({ type: 'hello', cls: isHost ? selectedCls.p1 : selectedCls.p2 });
                    };
                    ws.onmessage = (ev) => {
                        try { handleRoomMessage(JSON.parse(ev.data)); } catch (_) {}
                    };
                } catch (_) {}

                try {
                    if (typeof Peer !== 'undefined') {
                        const hostPeerId = 'duo-fps-room-' + clean.toLowerCase();
                        const attachConn = (conn) => {
                            conn.on('open', () => {
                                if (!peerConns.includes(conn)) peerConns.push(conn);
                                conn.send({
                                    sender: clientId,
                                    room: clean,
                                    role: isHost ? 'host' : 'guest',
                                    type: 'hello',
                                    cls: isHost ? selectedCls.p1 : selectedCls.p2,
                                    mode,
                                    mapKey: currentMapKey
                                });
                            });
                            conn.on('data', (data) => handleRoomMessage(data));
                            conn.on('close', () => {
                                peerConns = peerConns.filter((x) => x !== conn);
                            });
                        };
                        if (isHost) {
                            peer = new Peer(hostPeerId);
                            peer.on('connection', attachConn);
                        } else {
                            peer = new Peer();
                            peer.on('open', () => {
                                const conn = peer.connect(hostPeerId, { reliable: true });
                                attachConn(conn);
                            });
                        }
                    }
                } catch (_) {}

                sendRoomMsg({ type: 'hello', cls: isHost ? selectedCls.p1 : selectedCls.p2 });
                presenceTimer = setInterval(() => {
                    if (!roomCode) return;
                    sendRoomMsg({ type: 'presence', cls: isHost ? selectedCls.p1 : selectedCls.p2, mode, mapKey: currentMapKey });
                }, 1500);

                const card = document.getElementById('friendCard');
                card.className = 'friend-card online';
                card.textContent = isHost
                    ? ` + "`" + `Создана комната ${clean} · Вы хост (Игрок 1)` + "`" + `
                    : ` + "`" + `Вы вошли в комнату ${clean} · Ожидание старта хоста` + "`" + `;
                updateLobbyUI();
            }

            function rollUpgrades(p) {
                const pool = UPGRADES.slice(), res = [];
                while (res.length < 3 && pool.length > 0) res.push(pool.splice(Math.floor(Math.random() * pool.length), 1)[0]);
                p.upgradeChoices = res;
            }
            function applyUpgrade(p, id) {
                if (id === 'dmg') p.dmg *= 1.22;
                else if (id === 'aspd') p.cdBase = Math.max(0.11, p.cdBase * 0.84);
                else if (id === 'hp') { p.maxHp += 65; p.hp = Math.min(p.maxHp, p.hp + 90); }
                else if (id === 'spd') p.spd *= 1.14;
                else if (id === 'lifesteal') p.lifesteal += 0.04;
                else if (id === 'multi') { if (p.cls === 'warrior') p.range *= 1.22; else p.multi += 1; }
                else if (id === 'critChance') p.critChance = Math.min(0.85, p.critChance + 0.12);
                else if (id === 'critMult') p.critMult += 0.35;
                else if (id === 'armor') p.armor = Math.min(0.75, p.armor + 0.12);
                else if (id === 'regen') p.regen += 3.5;
                else if (id === 'magnet') p.magnet *= 1.45;
                else if (id === 'dashCd') p.dashCdBase = Math.max(0.45, p.dashCdBase * 0.8);
                else if (id === 'thorns') p.thorns += 0.35;
                p.pendingUpgrades = Math.max(0, p.pendingUpgrades - 1);
                if (p.pendingUpgrades > 0) rollUpgrades(p); else p.upgradeChoices = [];
                renderUpgradeLayer();
            }
            function renderUpgradeLayer() {
                const layer = document.getElementById('upgradeLayer'), col1 = document.getElementById('upgColP1'), col2 = document.getElementById('upgColP2');
                col1.innerHTML = ''; col2.innerHTML = '';
                let any = false;
                players.forEach((p) => {
                    if (!p || (p.id === 2 && !hasP2() && mode !== 'duel')) return;
                    const col = p.id === 1 ? col1 : col2;
                    if (p.pendingUpgrades > 0) {
                        any = true;
                        if (!p.upgradeChoices.length) rollUpgrades(p);
                        col.style.display = 'flex';
                        const head = document.createElement('div');
                        head.style.fontWeight = '900'; head.style.fontSize = '13px';
                        head.textContent = ` + "`" + `И${p.id} · УР.${p.level} (выборов: ${p.pendingUpgrades})` + "`" + `;
                        col.appendChild(head);
                        p.upgradeChoices.forEach((u) => {
                            const btn = document.createElement('button');
                            btn.type = 'button';
                            btn.className = 'upg-card';
                            btn.innerHTML = ` + "`" + `<div style="font-weight:900;font-size:14px;">${u.title}</div><div style="font-size:12px;color:#cbd5e1;">${u.desc}</div>` + "`" + `;
                            btn.addEventListener('click', () => applyUpgrade(p, u.id));
                            col.appendChild(btn);
                        });
                    } else col.style.display = 'none';
                });
                layer.style.display = any ? 'flex' : 'none';
                if (!any && state === 'upgrade') state = 'playing';
            }

            function spawnEnemy(type = 'normal') {
                const spots = currentMap.enemySpawns || [[2,2],[21,2],[2,21],[21,21],[12,2],[12,21]];
                const sp = spots[Math.floor(Math.random() * spots.length)];
                const sc = Math.pow(1.22, wave - 1);
                if (type === 'final_boss') {
                    enemies.push({
                        type: 'boss', isFinal: true, key: 'goose_sombrero', name: FINAL_BOSS_GOOSE.name,
                        color: FINAL_BOSS_GOOSE.color, accent: FINAL_BOSS_GOOSE.accent,
                        x: sp[0] + 0.5, y: sp[1] + 0.5, radius: 0.82,
                        hp: Math.round(1450 * sc), maxHp: Math.round(1450 * sc),
                        dmg: Math.round(38 * sc), speed: 1.55 + wave * 0.04,
                        xp: 320, gold: 220, gunCd: 1.35, flash: 0, hitCd: 0, hitFlash: 0
                    });
                    Sound.kochBratan();
                    addText(width / 2, height * 0.34, 'КОЧ БРАТАН! ЭЛЬ ГУСО!', '#facc15', 24);
                    return;
                }
                if (type === 'boss') {
                    const idx = (Math.floor(wave / 3) - 1 + BOSS_ROSTER.length) % BOSS_ROSTER.length;
                    const spec = BOSS_ROSTER[idx];
                    enemies.push({
                        type: 'boss', isFinal: false, key: spec.key, name: spec.name,
                        color: spec.color, accent: spec.accent,
                        x: sp[0] + 0.5, y: sp[1] + 0.5, radius: 0.72,
                        hp: Math.round(780 * sc), maxHp: Math.round(780 * sc),
                        dmg: Math.round(30 * sc), speed: 1.35 + wave * 0.04,
                        xp: 140, gold: 95, hitCd: 0, hitFlash: 0
                    });
                    Sound.bossRoar();
                    addText(width / 2, height * 0.34, ` + "`" + `И-А-А! ${spec.name}!` + "`" + `, '#fbbf24', 22);
                    return;
                }
                const mk = MOB_KINDS[Math.floor(Math.random() * MOB_KINDS.length)];
                enemies.push({
                    type: 'normal', key: mk.key, x: sp[0] + 0.5, y: sp[1] + 0.5, radius: 0.44,
                    hp: Math.round(68 * sc), maxHp: Math.round(68 * sc),
                    dmg: Math.round(22 * sc), speed: 1.45 + wave * 0.05,
                    xp: 20, gold: 12, color: mk.color, accent: mk.accent, hitCd: 0, hitFlash: 0
                });
            }

            function spawnWave(w) {
                wave = w;
                const isFinalBoss = (w >= 9 && w % 3 === 0);
                const isBossWave = (w % 3 === 0);
                enemiesToSpawn = isBossWave ? 6 + w * 2 : 8 + w * 3;
                spawnTimer = 0.35;
                if (isFinalBoss) spawnEnemy('final_boss'); else if (isBossWave) spawnEnemy('boss');
                addText(
                    width / 2, height * 0.25,
                    isFinalBoss ? '⚠️ ФИНАЛЬНЫЙ БОСС: ЭЛЬ ГУСО!' : (isBossWave ? ` + "`" + `БОСС-ВОЛНА ${w}!` + "`" + ` : ` + "`" + `ВОЛНА ${w}` + "`" + `),
                    isFinalBoss ? '#facc15' : '#38bdf8', 22
                );
            }

            function spawnDuelRound() {
                enemies = []; projectiles = [];
                const d1 = currentMap.duelP1, d2 = currentMap.duelP2;
                players[0].x = d1[0]; players[0].y = d1[1]; players[0].angle = d1[2]; players[0].hp = players[0].maxHp;
                players[0].invulnTimer = 0.6;
                if (players[1]) {
                    players[1].x = d2[0]; players[1].y = d2[1]; players[1].angle = d2[2]; players[1].hp = players[1].maxHp;
                    players[1].invulnTimer = 0.6;
                }
                addText(width / 2, height * 0.3, ` + "`" + `ДУЭЛЬ ${duelScore.p1} : ${duelScore.p2}` + "`" + `, '#facc15', 24);
            }

            function launchMatchFromConfig(cfg) {
                if (cfg) {
                    if (cfg.mode) mode = cfg.mode;
                    if (cfg.mapKey && MAPS[cfg.mapKey]) currentMapKey = cfg.mapKey;
                    if (!isHost && cfg.hostCls) selectedCls.p1 = cfg.hostCls;
                }
                Sound.init(); reset(true);
                document.getElementById('menuOverlay').classList.add('hidden');
                document.getElementById('pauseOverlay').classList.add('hidden');
                document.getElementById('endOverlay').classList.add('hidden');
                state = 'playing';
                if (mode === 'coop') spawnWave(1); else spawnDuelRound();
            }

            function startMatch() {
                sendRoomMsg({
                    type: 'start_game',
                    mode,
                    mapKey: currentMapKey,
                    hostCls: selectedCls.p1
                });
                launchMatchFromConfig({ mode, mapKey: currentMapKey, hostCls: selectedCls.p1 });
            }

            function findAimTarget(p) {
                let best = null, bestScore = 0.65;
                const list = mode === 'duel' ? players.filter((o) => o.id !== p.id && o.hp > 0) : enemies;
                for (let i = 0; i < list.length; i++) {
                    const t = list[i], dist = Math.hypot(t.x - p.x, t.y - p.y);
                    if (dist > p.range) continue;
                    let diff = Math.atan2(t.y - p.y, t.x - p.x) - p.angle;
                    while (diff > Math.PI) diff -= Math.PI * 2; while (diff < -Math.PI) diff += Math.PI * 2;
                    if (Math.abs(diff) < bestScore) { bestScore = Math.abs(diff); best = t; }
                }
                return best;
            }

            function handleEnemyDeath(e, p) {
                const idx = enemies.indexOf(e);
                if (idx === -1) return;
                p.kills += 1;
                cameraShake = Math.min(16, cameraShake + (e.type === 'boss' ? 12 : 3));
                const drops = e.type === 'boss' ? 8 : 2;
                const xpVal = Math.max(1, Math.round((e.xp || 20) / drops));
                const goldVal = Math.max(1, Math.round((e.gold || 12) / drops));
                for (let k = 0; k < drops; k++) {
                    pushLimited(pickups, {
                        x: e.x + (Math.random() - 0.5) * 0.6,
                        y: e.y + (Math.random() - 0.5) * 0.6,
                        xp: xpVal, gold: goldVal
                    }, LIMITS.pickups);
                }
                addParticles(e.x, e.y, e.color, e.type === 'boss' ? 16 : 6);
                enemies.splice(idx, 1);
            }

            function hurtPlayer(p, rawDmg, attacker, isEnemy = true) {
                if (!p || p.invulnTimer > 0 || p.hp <= 0) return;
                const dmg = Math.max(4, Math.round(rawDmg * (1 - p.armor)));
                p.hp = Math.max(0, p.hp - dmg);
                p.invulnTimer = isEnemy ? 0.82 : 0.35; p.flashTimer = 0.22;
                cameraShake = Math.min(14, cameraShake + 7);
                addText(width / 2, height * 0.62, ` + "`" + `-${dmg}` + "`" + `, '#ef4444', 20);
                addParticles(p.x, p.y, '#ef4444', 6); Sound.hit(false);
                if (isEnemy && mode === 'coop' && attacker && typeof attacker.hp === 'number') {
                    const pushAng = Math.atan2(p.y - attacker.y, p.x - attacker.x);
                    const px = p.x + Math.cos(pushAng) * 0.45, py = p.y + Math.sin(pushAng) * 0.45;
                    if (!isBlocked(px, p.y, p.radius)) p.x = px;
                    if (!isBlocked(p.x, py, p.radius)) p.y = py;
                    if (p.thorns > 0) {
                        const refl = Math.round(dmg * p.thorns);
                        attacker.hp -= refl; attacker.hitFlash = 0.16;
                        addText(width / 2, height * 0.4, ` + "`" + `🌵${refl}` + "`" + `, '#4ade80', 16);
                        if (attacker.hp <= 0) handleEnemyDeath(attacker, p);
                    }
                }
            }

            function performAttack(p, isUlt = false) {
                if (isUlt) Sound.ult(); else Sound.shot(p.cls);
                p.weaponRecoil = isUlt ? 1.0 : 0.6;
                p.weaponSwing = 1.0;
                const target = findAimTarget(p);
                let aim = p.angle;
                if (target && (p.cls === 'mage' || p.cls === 'archer')) {
                    let diff = Math.atan2(target.y - p.y, target.x - p.x) - p.angle;
                    while (diff > Math.PI) diff -= Math.PI * 2; while (diff < -Math.PI) diff += Math.PI * 2;
                    aim = p.angle + diff * 0.72;
                }
                if (isUlt) pushLimited(ultRings, { x: p.x, y: p.y, r: 0.4, maxR: 6.5, life: 0.55, maxLife: 0.55, color: CLASS_BASE[p.cls].color }, 16);
                if (p.cls === 'warrior' || isUlt) {
                    const rad = isUlt ? 6.2 : p.range, mult = isUlt ? 2.5 : 1;
                    pushLimited(slashArcs, { life: 0.28, maxLife: 0.28, color: isUlt ? '#facc15' : '#22d3ee' }, 12);
                    const targets = mode === 'duel' ? players.filter((o) => o.id !== p.id && o.hp > 0) : enemies;
                    for (let i = targets.length - 1; i >= 0; i--) {
                        const t = targets[i];
                        if (Math.hypot(t.x - p.x, t.y - p.y) <= rad) {
                            const isCrit = Math.random() < p.critChance;
                            const dmg = Math.round(p.dmg * mult * (isCrit ? p.critMult : 1));
                            p.totalDmg += dmg; p.hp = Math.min(p.maxHp, p.hp + dmg * p.lifesteal);
                            t.hitFlash = 0.16;
                            addText(width / 2 + (Math.random() - 0.5) * 90, height * 0.44, isCrit ? ` + "`" + `💥${dmg}` + "`" + ` : ` + "`" + `${dmg}` + "`" + `, isCrit ? '#facc15' : '#fff', 18);
                            Sound.hit(isCrit);
                            if (mode === 'duel') hurtPlayer(t, dmg, p, false);
                            else { t.hp -= dmg; addParticles(t.x, t.y, '#22d3ee', 5); }
                        }
                    }
                    if (!isUlt) return;
                }
                const count = isUlt ? Math.max(7, p.multi + 5) : Math.max(1, p.multi);
                for (let i = 0; i < count; i++) {
                    const ang = aim + (i - (count - 1) / 2) * (isUlt ? 0.16 : 0.12);
                    const spd = p.cls === 'archer' ? 16 : 12;
                    pushLimited(projectiles, {
                        x: p.x + Math.cos(ang) * 0.65, y: p.y + Math.sin(ang) * 0.65,
                        vx: Math.cos(ang) * spd, vy: Math.sin(ang) * spd, speed: spd, angle: ang, trail: [],
                        kind: isUlt ? 'ult' : p.cls, color: isUlt ? '#facc15' : (p.cls === 'mage' ? '#c084fc' : '#4ade80'),
                        ownerId: p.id, owner: p, dmgMult: isUlt ? 1.9 : 1, life: 1.65, homing: true
                    }, LIMITS.projectiles);
                }
            }

            function grantXp(p, xp, gold) {
                p.xp += xp; p.gold += gold; p.ultCharge = Math.min(100, p.ultCharge + 14);
                while (p.xp >= p.xpNext) {
                    p.xp -= p.xpNext; p.level += 1; p.xpNext = Math.round(p.xpNext * 1.35);
                    p.maxHp += 35; p.hp = p.maxHp; p.pendingUpgrades += 1; rollUpgrades(p);
                    addText(width / 2, height * 0.34, ` + "`" + `УРОВЕНЬ ${p.level}!` + "`" + `, '#facc15', 22);
                }
                if (p.pendingUpgrades > 0 && state === 'playing') { state = 'upgrade'; renderUpgradeLayer(); }
            }

            function finishMatch(title) {
                state = 'gameover';
                document.getElementById('endTitle').textContent = title;
                document.getElementById('endStats').innerHTML = players.map((pl) => ` + "`" + `
                    <div class="card-box">
                        <div style="font-weight:900;color:${pl.id === 1 ? '#22d3ee' : '#fb923c'};">Игрок ${pl.id} (${CLASS_NAMES[pl.cls]})</div>
                        <div>Уровень: ${pl.level}</div><div>Золото: 🪙 ${pl.gold}</div>
                        <div>Урон: ${Math.round(pl.totalDmg)}</div><div>Убийств: ${pl.kills}</div>
                    </div>
                ` + "`" + `).join('');
                document.getElementById('endOverlay').classList.remove('hidden');
            }

            function syncHud() {
                const p1 = players[0], p2 = players[1];
                if (p1) {
                    document.getElementById('p1Label').textContent = ` + "`" + `И1 · УР.${p1.level}` + "`" + `;
                    document.getElementById('p1Gold').textContent = ` + "`" + `🪙 ${p1.gold}` + "`" + `;
                    document.getElementById('p1HpBar').style.width = ` + "`" + `${(p1.hp / p1.maxHp) * 100}%` + "`" + `;
                    document.getElementById('p1XpBar').style.width = ` + "`" + `${(p1.xp / p1.xpNext) * 100}%` + "`" + `;
                    document.getElementById('p1UltBar').style.width = ` + "`" + `${p1.ultCharge}%` + "`" + `;
                }
                if (p2 && (hasP2() || mode === 'duel')) {
                    document.getElementById('p2Hud').style.display = 'block';
                    document.getElementById('p2Label').textContent = ` + "`" + `И2 · УР.${p2.level}` + "`" + `;
                    document.getElementById('p2Gold').textContent = ` + "`" + `🪙 ${p2.gold}` + "`" + `;
                    document.getElementById('p2HpBar').style.width = ` + "`" + `${(p2.hp / p2.maxHp) * 100}%` + "`" + `;
                    document.getElementById('p2XpBar').style.width = ` + "`" + `${(p2.xp / p2.xpNext) * 100}%` + "`" + `;
                    document.getElementById('p2UltBar').style.width = ` + "`" + `${p2.ultCharge}%` + "`" + `;
                } else {
                    document.getElementById('p2Hud').style.display = 'none';
                }
                document.getElementById('waveBadge').textContent = mode === 'coop' ? ` + "`" + `ВОЛНА ${wave}` + "`" + ` : ` + "`" + `ДУЭЛЬ ${duelScore.p1}:${duelScore.p2}` + "`" + `;
                const boss = enemies.find((e) => e.type === 'boss'), bossHud = document.getElementById('bossHud');
                if (boss && state === 'playing') {
                    bossHud.style.display = 'block';
                    document.getElementById('bossName').textContent = ` + "`" + `👑 ${boss.name}` + "`" + `;
                    document.getElementById('bossHpFill').style.width = ` + "`" + `${Math.max(0, (boss.hp / boss.maxHp) * 100)}%` + "`" + `;
                } else bossHud.style.display = 'none';
            }

            function projectBox3D(p, cx, cy, cz, w, h, d, fov, horizonY) {
                const dx = cx - p.x, dy = cy - p.y;
                const fwdX = Math.cos(p.angle), fwdY = Math.sin(p.angle);
                const rightX = -fwdY, rightY = fwdX;
                const rz = dx * fwdX + dy * fwdY;
                const rx = dx * rightX + dy * rightY;
                if (rz <= Z_NEAR) return null;
                const projScale = (height * 0.72) / rz;
                const sx = width * 0.5 + (rx / rz) * (width * 0.5) / Math.tan(fov * 0.5);
                const baseScreenY = horizonY + (0.5 - cz) * projScale;
                return { sx, sy: baseScreenY, w: Math.min(width * 0.65, w * projScale), h: Math.min(height * 0.68, h * projScale), d: d * projScale, rz, rx };
            }

            function drawEnemyHealthBar(sx, topY, hp, maxHp, isBoss, name) {
                const ratio = Math.max(0, Math.min(1, hp / Math.max(1, maxHp)));
                const barW = isBoss ? 128 : 74, barH = isBoss ? 14 : 10;
                const x = sx - barW * 0.5, y = topY - (isBoss ? 22 : 16);
                if (isBoss && name) {
                    ctx.font = '900 11px sans-serif'; ctx.textAlign = 'center';
                    ctx.fillStyle = '#020617'; ctx.fillText(name, sx + 1, y - 5);
                    ctx.fillStyle = '#fef08a'; ctx.fillText(name, sx, y - 6);
                }
                const fillCol = ratio > 0.55 ? '#22c55e' : (ratio > 0.25 ? '#eab308' : '#ef4444');
                ctx.fillStyle = 'rgba(2, 6, 23, 0.92)'; ctx.fillRect(x - 2, y - 2, barW + 4, barH + 4);
                ctx.fillStyle = fillCol; ctx.fillRect(x, y, barW * ratio, barH);
                ctx.strokeStyle = isBoss ? '#fef08a' : '#fca5a5'; ctx.lineWidth = 1.5; ctx.strokeRect(x - 2, y - 2, barW + 4, barH + 4);
                ctx.font = ` + "`" + `900 ${isBoss ? 10 : 8}px sans-serif` + "`" + `; ctx.textAlign = 'center'; ctx.fillStyle = '#ffffff';
                ctx.fillText(` + "`" + `${Math.max(0, Math.ceil(hp))}/${Math.ceil(maxHp)}` + "`" + `, sx, y + barH - (isBoss ? 2.5 : 1.5));
            }

            function drawBox3D(p, cx, cy, cz, w, h, d, colFront, colSide, colTop, fov, horizonY) {
                const b = projectBox3D(p, cx, cy, cz, w, h, d, fov, horizonY);
                if (!b) return null;
                const halfW = b.w * 0.5, sideOff = Math.min(b.w * 0.28, b.d * 0.35) * (b.rx >= 0 ? -1 : 1), topY = b.sy - b.h;
                ctx.fillStyle = colSide;
                ctx.beginPath();
                ctx.moveTo(b.sx + (sideOff < 0 ? -halfW : halfW), topY);
                ctx.lineTo(b.sx + (sideOff < 0 ? -halfW : halfW) + sideOff, topY - Math.abs(sideOff) * 0.32);
                ctx.lineTo(b.sx + (sideOff < 0 ? -halfW : halfW) + sideOff, b.sy - Math.abs(sideOff) * 0.32);
                ctx.lineTo(b.sx + (sideOff < 0 ? -halfW : halfW), b.sy);
                ctx.closePath(); ctx.fill();
                ctx.fillStyle = colFront; ctx.fillRect(b.sx - halfW, topY, b.w, b.h);
                ctx.fillStyle = colTop;
                ctx.beginPath();
                ctx.moveTo(b.sx - halfW, topY); ctx.lineTo(b.sx - halfW + sideOff, topY - Math.abs(sideOff) * 0.32);
                ctx.lineTo(b.sx + halfW + sideOff, topY - Math.abs(sideOff) * 0.32); ctx.lineTo(b.sx + halfW, topY);
                ctx.closePath(); ctx.fill();
                ctx.strokeStyle = 'rgba(15, 23, 42, 0.65)'; ctx.lineWidth = 1.2; ctx.strokeRect(b.sx - halfW, topY, b.w, b.h);
                return b;
            }

            function drawEnemy3D(p, e, fov, bob, horizonY, isOccludedFn) {
                const hop = Math.abs(Math.sin(bob + e.x)) * 0.08;
                const flash = e.hitFlash > 0;
                const bodyCol = flash ? '#ffffff' : e.color;
                const accentCol = flash ? '#fef08a' : e.accent;
                if (e.isFinal) {
                    drawBox3D(p, e.x, e.y, 0.28 + hop, 0.78, 0.54, 0.84, bodyCol, '#cbd5e1', '#ffffff', fov, horizonY);
                    const head = drawBox3D(p, e.x, e.y, 0.82 + hop, 0.46, 0.36, 0.44, bodyCol, '#cbd5e1', '#ffffff', fov, horizonY);
                    drawBox3D(p, e.x, e.y, 1.06 + hop, 1.25, 0.10, 1.25, '#eab308', '#a16207', '#fde047', fov, horizonY);
                    if (head && (!isOccludedFn || !isOccludedFn(head.sx, head.rz, head.w * 0.5))) {
                        drawEnemyHealthBar(head.sx, head.sy - head.h * 1.65, e.hp, e.maxHp, true, e.name);
                    }
                    return;
                }
                if (e.type === 'boss') {
                    drawBox3D(p, e.x, e.y, 0.32 + hop, 0.88, 0.56, 0.96, bodyCol, '#334155', accentCol, fov, horizonY);
                    const head = drawBox3D(p, e.x, e.y, 0.82 + hop, 0.52, 0.44, 0.50, bodyCol, '#1e293b', accentCol, fov, horizonY);
                    if (head && (!isOccludedFn || !isOccludedFn(head.sx, head.rz, head.w * 0.5))) {
                        drawEnemyHealthBar(head.sx, head.sy - head.h * 1.3, e.hp, e.maxHp, true, e.name);
                    }
                    return;
                }
                drawBox3D(p, e.x, e.y, 0.28 + hop, 0.56, 0.48, 0.52, bodyCol, accentCol, '#f8fafc', fov, horizonY);
                const head = drawBox3D(p, e.x, e.y, 0.68 + hop, 0.38, 0.32, 0.36, flash ? '#ffffff' : '#f8fafc', accentCol, bodyCol, fov, horizonY);
                if (head && (!isOccludedFn || !isOccludedFn(head.sx, head.rz, head.w * 0.5))) {
                    drawEnemyHealthBar(head.sx, head.sy - head.h, e.hp, e.maxHp, false, null);
                }
            }

            function drawFirstPersonWeapon(p) {
                const bobY = Math.sin(p.walkBob) * 8;
                const recY = p.weaponRecoil * 24;
                const swX = Math.sin(p.weaponSwing * Math.PI) * 32;
                const baseX = width * 0.66 - swX, baseY = height * 0.78 + bobY + recY;
                ctx.save();
                ctx.fillStyle = CLASS_BASE[p.cls].color;
                ctx.strokeStyle = '#0f172a'; ctx.lineWidth = 3;
                ctx.beginPath(); ctx.roundRect(baseX, baseY, 110, 140, 22); ctx.fill(); ctx.stroke();
                ctx.restore();
            }

            function drawRadar(p) {
                const size = radarCanvas.width, scale = (size - 8) / MAP_SIZE;
                rctx.clearRect(0, 0, size, size);
                rctx.fillStyle = 'rgba(2, 6, 23, 0.88)'; rctx.fillRect(0, 0, size, size);
                for (let y = 0; y < MAP_SIZE; y++) {
                    for (let x = 0; x < MAP_SIZE; x++) {
                        if (WORLD_MAP[y][x] !== 0) {
                            rctx.fillStyle = WORLD_MAP[y][x] === 2 ? '#38bdf8' : '#475569';
                            rctx.fillRect(4 + x * scale, 4 + y * scale, Math.ceil(scale), Math.ceil(scale));
                        }
                    }
                }
                enemies.forEach((e) => {
                    rctx.fillStyle = e.type === 'boss' ? '#facc15' : '#f43f5e';
                    rctx.beginPath(); rctx.arc(4 + e.x * scale, 4 + e.y * scale, e.type === 'boss' ? 3.5 : 2, 0, Math.PI * 2); rctx.fill();
                });
                const px = 4 + p.x * scale, py = 4 + p.y * scale;
                rctx.fillStyle = '#22d3ee'; rctx.beginPath(); rctx.arc(px, py, 3.2, 0, Math.PI * 2); rctx.fill();
                rctx.strokeStyle = '#fef08a'; rctx.lineWidth = 2;
                rctx.beginPath(); rctx.moveTo(px, py); rctx.lineTo(px + Math.cos(p.angle) * 11, py + Math.sin(p.angle) * 11); rctx.stroke();
            }

            function update(dt) {
                if (state !== 'playing') return;
                const p = players[0]; if (!p) return;
                let kx = 0, ky = 0;
                if (keys['KeyA'] || keys['ArrowLeft']) kx -= 1;
                if (keys['KeyD'] || keys['ArrowRight']) kx += 1;
                if (keys['KeyW'] || keys['ArrowUp']) ky += 1;
                if (keys['KeyS'] || keys['ArrowDown']) ky -= 1;
                if (keys['KeyQ']) p.angle -= 2.7 * lookSensitivity * dt;
                if (keys['KeyE']) p.angle += 2.7 * lookSensitivity * dt;
                if (keys['KeyF']) p.atkHeld = true; else if (!document.getElementById('atkP1').classList.contains('active')) p.atkHeld = false;
                if (keys['KeyG']) { p.dashPressed = true; keys['KeyG'] = false; }
                if (keys['KeyR']) { p.ultPressed = true; keys['KeyR'] = false; }

                const mx = kx || p.moveX, my = ky || -p.moveY;
                const fwdX = Math.cos(p.angle), fwdY = Math.sin(p.angle), rightX = -fwdY, rightY = fwdX;
                p.hp = Math.min(p.maxHp, p.hp + p.regen * dt);
                p.atkTimer = Math.max(0, p.atkTimer - dt); p.dashCd = Math.max(0, p.dashCd - dt);
                p.invulnTimer = Math.max(0, p.invulnTimer - dt); p.flashTimer = Math.max(0, p.flashTimer - dt);
                p.weaponRecoil = Math.max(0, p.weaponRecoil - dt * 3.5);
                p.weaponSwing = Math.max(0, p.weaponSwing - dt * 4.2);
                cameraShake = Math.max(0, cameraShake - dt * 28); fovKick = Math.max(0, fovKick - dt * 0.65);

                const spd = p.dashTimer > 0 ? p.spd * 2.45 : p.spd;
                if (p.dashTimer > 0) { p.dashTimer -= dt; pushLimited(dashAfterimages, { x: p.x, y: p.y, life: 0.25, color: CLASS_BASE[p.cls].color }, 12); }
                document.getElementById('dashFx').classList.toggle('active', p.dashTimer > 0);

                const stepX = (fwdX * my + rightX * mx) * spd * dt, stepY = (fwdY * my + rightY * mx) * spd * dt;
                if (!isBlocked(p.x + stepX, p.y, p.radius)) p.x += stepX;
                if (!isBlocked(p.x, p.y + stepY, p.radius)) p.y += stepY;
                if (Math.hypot(stepX, stepY) > 0.002) p.walkBob += dt * 11;

                if (p.dashPressed) { p.dashPressed = false; if (p.dashCd <= 0) { p.dashTimer = 0.2; p.dashCd = p.dashCdBase; p.invulnTimer = Math.max(p.invulnTimer, 0.32); fovKick = 0.24; Sound.tone(620, 0.14, 'triangle', 0.06, 260); } }
                if (p.ultPressed) { p.ultPressed = false; if (p.ultCharge >= 100) { p.ultCharge = 0; performAttack(p, true); } }
                if (p.atkHeld && p.atkTimer <= 0) { performAttack(p, false); p.atkTimer = p.cdBase; }

                if ((channel || (ws && ws.readyState === WebSocket.OPEN) || (peerConns && peerConns.length)) && performance.now() - lastNetSend > 90) {
                    lastNetSend = performance.now();
                    sendRoomMsg({ type: 'state', x: p.x, y: p.y, angle: p.angle, hp: p.hp, maxHp: p.maxHp, level: p.level, gold: p.gold });
                }
                document.getElementById('crosshair').classList.toggle('locked', !!findAimTarget(p));

                for (let i = projectiles.length - 1; i >= 0; i--) {
                    const pr = projectiles[i]; pr.life -= dt;
                    if (pr.life <= 0) { projectiles.splice(i, 1); continue; }
                    pr.trail.push({ x: pr.x, y: pr.y }); if (pr.trail.length > 7) pr.trail.shift();
                    if (pr.homing && pr.ownerId !== 99 && mode === 'coop') {
                        let near = null, nearD = 6.5;
                        for (let j = 0; j < enemies.length; j++) { const d = Math.hypot(enemies[j].x - pr.x, enemies[j].y - pr.y); if (d < nearD) { nearD = d; near = enemies[j]; } }
                        if (near) {
                            let diff = Math.atan2(near.y - pr.y, near.x - pr.x) - pr.angle;
                            while (diff > Math.PI) diff -= Math.PI * 2; while (diff < -Math.PI) diff += Math.PI * 2;
                            pr.angle += Math.max(-5.5 * dt, Math.min(5.5 * dt, diff));
                            pr.vx = Math.cos(pr.angle) * pr.speed; pr.vy = Math.sin(pr.angle) * pr.speed;
                        }
                    }
                    pr.x += pr.vx * dt; pr.y += pr.vy * dt;
                    if (isBlocked(pr.x, pr.y, 0.1)) { projectiles.splice(i, 1); continue; }
                    let hit = false;
                    if (pr.ownerId === 99) {
                        if (Math.hypot(p.x - pr.x, p.y - pr.y) <= p.radius + 0.35) { hurtPlayer(p, pr.dmg || 24, null, true); hit = true; }
                    } else if (mode === 'duel' && players[1]) {
                        const o = players[1];
                        if (Math.hypot(o.x - pr.x, o.y - pr.y) <= o.radius + 0.35) {
                            const dmg = Math.round(pr.owner.dmg * pr.dmgMult);
                            pr.owner.totalDmg += dmg; hurtPlayer(o, dmg, pr.owner, false); hit = true;
                        }
                    } else {
                        for (let j = enemies.length - 1; j >= 0; j--) {
                            const e = enemies[j];
                            if (Math.hypot(e.x - pr.x, e.y - pr.y) <= e.radius + 0.35) {
                                const isCrit = Math.random() < pr.owner.critChance, dmg = Math.round(pr.owner.dmg * pr.dmgMult * (isCrit ? pr.owner.critMult : 1));
                                pr.owner.totalDmg += dmg; pr.owner.hp = Math.min(pr.owner.maxHp, pr.owner.hp + dmg * pr.owner.lifesteal); e.hp -= dmg; e.hitFlash = 0.16;
                                addText(width / 2 + (Math.random() - 0.5) * 90, height * 0.45, isCrit ? ` + "`" + `💥${dmg}` + "`" + ` : ` + "`" + `${dmg}` + "`" + `, isCrit ? '#facc15' : '#fff', 17);
                                addParticles(e.x, e.y, pr.color, 4); Sound.hit(isCrit); hit = true; break;
                            }
                        }
                    }
                    if (hit) projectiles.splice(i, 1);
                }

                if (mode === 'coop') {
                    if (enemiesToSpawn > 0) { spawnTimer -= dt; if (spawnTimer <= 0) { spawnEnemy('normal'); enemiesToSpawn -= 1; spawnTimer = Math.max(0.35, 1.0 - wave * 0.05); } }
                    for (let i = enemies.length - 1; i >= 0; i--) {
                        const e = enemies[i]; if (!e) continue;
                        e.hitCd = Math.max(0, e.hitCd - dt); e.hitFlash = Math.max(0, e.hitFlash - dt);
                        const ang = Math.atan2(p.y - e.y, p.x - e.x), distToP = Math.hypot(p.x - e.x, p.y - e.y);
                        if (distToP > e.radius + p.radius + 0.22) {
                            const nx = e.x + Math.cos(ang) * e.speed * dt, ny = e.y + Math.sin(ang) * e.speed * dt;
                            if (!isBlocked(nx, e.y, e.radius)) e.x = nx; if (!isBlocked(e.x, ny, e.radius)) e.y = ny;
                        }
                        if (e.type === 'boss' && e.isFinal) {
                            e.gunCd -= dt;
                            if (e.gunCd <= 0) {
                                e.gunCd = 1.35; Sound.gunshot(); Sound.kochBratan();
                                [-0.22, -0.08, 0, 0.08, 0.22].forEach((sp) => {
                                    const a = ang + sp;
                                    pushLimited(projectiles, { x: e.x, y: e.y, vx: Math.cos(a) * 7.2, vy: Math.sin(a) * 7.2, speed: 7.2, angle: a, trail: [], kind: 'boss', color: '#facc15', ownerId: 99, dmg: Math.round(e.dmg * 0.68), life: 2.2, homing: false }, LIMITS.projectiles);
                                });
                            }
                        }
                        if (distToP <= e.radius + p.radius + 0.35 && e.hitCd <= 0) { hurtPlayer(p, e.dmg, e, true); e.hitCd = 0.82; }
                        if (e.hp <= 0) handleEnemyDeath(e, p);
                    }
                    if (enemiesToSpawn === 0 && enemies.length === 0) spawnWave(wave + 1);
                    if (p.hp <= 0) finishMatch('ПОРАЖЕНИЕ');
                } else {
                    const p2 = players[1];
                    if (p.hp <= 0) {
                        duelScore.p2 += 1;
                        if (duelScore.p2 >= 5) finishMatch('ПОБЕДА ИГРОКА 2 (ДУЭЛЬ)'); else spawnDuelRound();
                    } else if (p2 && p2.hp <= 0) {
                        duelScore.p1 += 1; p.kills += 1;
                        if (duelScore.p1 >= 5) finishMatch('ПОБЕДА ИГРОКА 1 (ДУЭЛЬ)'); else spawnDuelRound();
                    }
                }

                for (let i = pickups.length - 1; i >= 0; i--) {
                    const pk = pickups[i], d = Math.hypot(p.x - pk.x, p.y - pk.y);
                    if (d < p.magnet) { pk.x += ((p.x - pk.x) / Math.max(0.01, d)) * 6.5 * dt; pk.y += ((p.y - pk.y) / Math.max(0.01, d)) * 6.5 * dt; }
                    if (d < p.radius + 0.35) { grantXp(p, pk.xp, pk.gold); Sound.pickup(pk.gold > 0); pickups.splice(i, 1); }
                }
                for (let i = particles.length - 1; i >= 0; i--) { particles[i].x += particles[i].vx * dt; particles[i].y += particles[i].vy * dt; particles[i].life -= dt; if (particles[i].life <= 0) particles.splice(i, 1); }
                for (let i = dashAfterimages.length - 1; i >= 0; i--) { dashAfterimages[i].life -= dt; if (dashAfterimages[i].life <= 0) dashAfterimages.splice(i, 1); }
                for (let i = ultRings.length - 1; i >= 0; i--) { const r = ultRings[i]; r.life -= dt; r.r = r.maxR * (1 - r.life / r.maxLife); if (r.life <= 0) ultRings.splice(i, 1); }
                for (let i = slashArcs.length - 1; i >= 0; i--) { slashArcs[i].life -= dt; if (slashArcs[i].life <= 0) slashArcs.splice(i, 1); }
                for (let i = texts.length - 1; i >= 0; i--) { texts[i].y -= 34 * dt; texts[i].life -= dt; if (texts[i].life <= 0) texts.splice(i, 1); }
                syncHud();
            }

            function drawFPS() {
                const p = players[0] || { x: 5.5, y: 12.0, angle: 0, walkBob: 0, weaponRecoil: 0, weaponSwing: 0, flashTimer: 0, cls: 'warrior', dashTimer: 0 };
                const shX = (Math.random() - 0.5) * cameraShake, shY = (Math.random() - 0.5) * cameraShake;
                const horizonY = height * 0.52;
                ctx.save(); ctx.translate(shX, shY);

                const ceilGrad = ctx.createLinearGradient(0, 0, 0, horizonY);
                ceilGrad.addColorStop(0, currentMap.ceilTop); ceilGrad.addColorStop(1, currentMap.ceilBot);
                ctx.fillStyle = ceilGrad; ctx.fillRect(0, 0, width, horizonY);

                const floorGrad = ctx.createLinearGradient(0, horizonY, 0, height);
                floorGrad.addColorStop(0, currentMap.floorTop); floorGrad.addColorStop(1, currentMap.floorBot);
                ctx.fillStyle = floorGrad; ctx.fillRect(0, horizonY, width, height - horizonY);

                const rays = Math.ceil(width / RAY_STEP), fov = Math.PI / 2.6 + fovKick;
                const zBuffer = new Float32Array(rays);
                for (let i = 0; i < rays; i++) {
                    const camX = (i / rays) * 2 - 1, rayAngle = p.angle + Math.atan(camX * Math.tan(fov * 0.5));
                    const eyeX = Math.cos(rayAngle), eyeY = Math.sin(rayAngle);
                    let dist = 0, hitType = 0, side = 0;
                    while (dist < 28) {
                        dist += 0.08;
                        const tx = Math.floor(p.x + eyeX * dist), ty = Math.floor(p.y + eyeY * dist);
                        if (tx < 0 || ty < 0 || tx >= MAP_SIZE || ty >= MAP_SIZE) { hitType = 1; break; }
                        if (WORLD_MAP[ty][tx] !== 0) {
                            hitType = WORLD_MAP[ty][tx];
                            const fx = (p.x + eyeX * dist) - tx, fy = (p.y + eyeY * dist) - ty;
                            side = (Math.abs(fx - 0.5) > Math.abs(fy - 0.5)) ? 1 : 0;
                            break;
                        }
                    }
                    const corrDist = Math.max(Z_NEAR, dist * Math.cos(rayAngle - p.angle));
                    zBuffer[i] = corrDist;
                    const wallH = Math.min(height * 1.15, (height * 0.72) / corrDist);
                    const fog = Math.max(0.16, 1 - corrDist / 26), shade = side ? 0.74 : 1.0;
                    const baseCol = hitType === 2 ? currentMap.pillarColor : currentMap.wallColor;
                    ctx.fillStyle = ` + "`" + `rgb(${Math.round(baseCol[0]*fog*shade)},${Math.round(baseCol[1]*fog*shade)},${Math.round(baseCol[2]*fog*shade)})` + "`" + `;
                    ctx.fillRect(i * RAY_STEP, horizonY - wallH * 0.5, RAY_STEP + 0.5, wallH);
                }

                function isOccluded(sx, rz, halfWidthPx = 0) {
                    const centerIdx = Math.floor(sx / RAY_STEP);
                    if (centerIdx >= 0 && centerIdx < rays && zBuffer[centerIdx] < rz - 0.15) return true;
                    if (halfWidthPx > 2) {
                        const leftIdx = Math.max(0, Math.min(rays - 1, Math.floor((sx - halfWidthPx * 0.65) / RAY_STEP)));
                        const rightIdx = Math.max(0, Math.min(rays - 1, Math.floor((sx + halfWidthPx * 0.65) / RAY_STEP)));
                        if (zBuffer[leftIdx] < rz - 0.15 && zBuffer[rightIdx] < rz - 0.15) return true;
                    }
                    return false;
                }

                const sprites = [];
                enemies.forEach((e) => sprites.push({ x: e.x, y: e.y, type: 'enemy', data: e }));
                projectiles.forEach((pr) => sprites.push({ x: pr.x, y: pr.y, type: 'proj', data: pr }));
                pickups.forEach((pk) => sprites.push({ x: pk.x, y: pk.y, type: 'pickup', data: pk }));
                if (players[1] && (hasP2() || mode === 'duel')) sprites.push({ x: players[1].x, y: players[1].y, type: 'mate', data: players[1] });
                sprites.sort((a, b) => Math.hypot(b.x - p.x, b.y - p.y) - Math.hypot(a.x - p.x, a.y - p.y));

                const bobPhase = performance.now() * 0.006;
                sprites.forEach((sp) => {
                    const dist = Math.hypot(sp.x - p.x, sp.y - p.y);
                    if (dist < Z_NEAR || dist > 20) return;
                    if (sp.type === 'pickup') {
                        const b = projectBox3D(p, sp.x, sp.y, 0.16, 0.18, 0.18, 0.18, fov, horizonY);
                        if (b && !isOccluded(b.sx, b.rz, b.w * 0.5)) {
                            ctx.fillStyle = sp.data.gold > 0 ? '#facc15' : '#38bdf8';
                            ctx.beginPath(); ctx.arc(b.sx, b.sy - b.h * 0.5, Math.max(4, b.w * 0.5), 0, Math.PI * 2); ctx.fill();
                        }
                        return;
                    }
                    if (sp.type === 'proj') {
                        const pr = sp.data;
                        const b = projectBox3D(p, pr.x, pr.y, 0.34, 0.26, 0.26, 0.26, fov, horizonY);
                        if (b && !isOccluded(b.sx, b.rz, b.w * 0.5)) {
                            ctx.fillStyle = pr.color;
                            ctx.beginPath(); ctx.arc(b.sx, b.sy - b.h * 0.5, Math.max(7, Math.min(24, b.w * 0.85)), 0, Math.PI * 2); ctx.fill();
                        }
                        return;
                    }
                    if (sp.type === 'mate') {
                        const mate = drawBox3D(p, sp.x, sp.y, 0.42, 0.42, 0.74, 0.42, CLASS_BASE[sp.data.cls].color, '#1e293b', '#f8fafc', fov, horizonY);
                        if (mate && !isOccluded(mate.sx, mate.rz, mate.w * 0.5)) {
                            drawEnemyHealthBar(mate.sx, mate.sy - mate.h, sp.data.hp, sp.data.maxHp, false, null);
                        }
                        return;
                    }
                    const eb = projectBox3D(p, sp.data.x, sp.data.y, 0.35, 0.6, 0.6, 0.6, fov, horizonY);
                    if (eb && !isOccluded(eb.sx, eb.rz, eb.w * 0.5)) drawEnemy3D(p, sp.data, fov, bobPhase, horizonY, isOccluded);
                });

                slashArcs.forEach((sa) => {
                    ctx.save(); ctx.globalAlpha = Math.max(0, sa.life / sa.maxLife);
                    ctx.strokeStyle = sa.color; ctx.lineWidth = 10;
                    ctx.beginPath(); ctx.arc(width * 0.5, height * 0.55, Math.min(width, height) * 0.32, -0.95, 0.95); ctx.stroke(); ctx.restore();
                });
                drawFirstPersonWeapon(p);
                if (p.flashTimer > 0) { ctx.fillStyle = ` + "`" + `rgba(239,68,68,${p.flashTimer * 1.2})` + "`" + `; ctx.fillRect(0, 0, width, height); }
                texts.forEach((tx) => {
                    ctx.save(); ctx.globalAlpha = Math.max(0, tx.life / tx.maxLife);
                    ctx.fillStyle = tx.color; ctx.font = ` + "`" + `900 ${tx.size}px sans-serif` + "`" + `; ctx.textAlign = 'center';
                    ctx.fillText(tx.text, tx.x, tx.y); ctx.restore();
                });
                ctx.restore();
                drawRadar(p);
            }

            function loop(now) {
                const dt = Math.min(0.05, Math.max(0, (now - lastFrameTime) / 1000));
                lastFrameTime = now; update(dt); drawFPS(); requestAnimationFrame(loop);
            }

            const joyZone = document.getElementById('joyP1'), joyKnob = document.getElementById('knobP1');
            let joyTouchId = null;
            function updateJoy(cx, cy) {
                const rect = joyZone.getBoundingClientRect(), maxR = rect.width * 0.34;
                let dx = cx - (rect.left + rect.width / 2), dy = cy - (rect.top + rect.height / 2);
                const d = Math.hypot(dx, dy); if (d > maxR) { dx = (dx / d) * maxR; dy = (dy / d) * maxR; }
                joyKnob.style.transform = ` + "`" + `translate(${dx}px, ${dy}px)` + "`" + `;
                if (players[0]) { players[0].moveX = dx / maxR; players[0].moveY = dy / maxR; }
            }
            joyZone.addEventListener('touchstart', (e) => {
                e.preventDefault(); e.stopPropagation(); Sound.init();
                const t = e.changedTouches[0];
                if (joyTouchId === null) { joyTouchId = t.identifier; updateJoy(t.clientX, t.clientY); }
            }, { passive: false });
            joyZone.addEventListener('touchmove', (e) => {
                e.preventDefault(); e.stopPropagation();
                for (let i = 0; i < e.changedTouches.length; i++) if (e.changedTouches[i].identifier === joyTouchId) updateJoy(e.changedTouches[i].clientX, e.changedTouches[i].clientY);
            }, { passive: false });
            const endJoy = (e) => {
                for (let i = 0; i < e.changedTouches.length; i++) {
                    if (e.changedTouches[i].identifier === joyTouchId) {
                        joyTouchId = null; joyKnob.style.transform = 'translate(0px, 0px)';
                        if (players[0]) { players[0].moveX = 0; players[0].moveY = 0; }
                    }
                }
            };
            joyZone.addEventListener('touchend', endJoy); joyZone.addEventListener('touchcancel', endJoy);

            const lookZone = document.getElementById('lookZone');
            let lookTouchId = null, lastLookX = 0;
            lookZone.addEventListener('touchstart', (e) => {
                for (let i = 0; i < e.changedTouches.length; i++) {
                    const t = e.changedTouches[i];
                    if (t.identifier !== joyTouchId && lookTouchId === null) { lookTouchId = t.identifier; lastLookX = t.clientX; }
                }
            }, { passive: true });
            lookZone.addEventListener('touchmove', (e) => {
                for (let i = 0; i < e.changedTouches.length; i++) {
                    const t = e.changedTouches[i];
                    if (t.identifier === lookTouchId && players[0]) { players[0].angle += (t.clientX - lastLookX) * 0.0085 * lookSensitivity; lastLookX = t.clientX; }
                }
            }, { passive: true });
            const endLook = (e) => { for (let i = 0; i < e.changedTouches.length; i++) if (e.changedTouches[i].identifier === lookTouchId) lookTouchId = null; };
            lookZone.addEventListener('touchend', endLook); lookZone.addEventListener('touchcancel', endLook);

            window.addEventListener('keydown', (e) => { keys[e.code] = true; });
            window.addEventListener('keyup', (e) => { keys[e.code] = false; });

            function bindBtn(id, fnDown, fnUp) {
                const btn = document.getElementById(id);
                const down = (e) => { e.preventDefault(); e.stopPropagation(); Sound.init(); btn.classList.add('active'); fnDown(); };
                const up = (e) => { if (e && e.target === btn) e.stopPropagation(); btn.classList.remove('active'); if (fnUp) fnUp(); };
                btn.addEventListener('touchstart', down, { passive: false }); btn.addEventListener('mousedown', down);
                btn.addEventListener('touchend', up); btn.addEventListener('touchcancel', up); window.addEventListener('mouseup', up);
            }
            bindBtn('atkP1', () => { if (players[0]) players[0].atkHeld = true; }, () => { if (players[0]) players[0].atkHeld = false; });
            bindBtn('dashP1', () => { if (players[0]) players[0].dashPressed = true; });
            bindBtn('ultP1', () => { if (players[0]) players[0].ultPressed = true; });

            document.querySelectorAll('#clsP1 .choice-btn').forEach((b) => b.addEventListener('click', () => {
                selectedCls.p1 = b.dataset.cls;
                document.querySelectorAll('#clsP1 .choice-btn').forEach((x) => x.classList.toggle('active-p1', x.dataset.cls === selectedCls.p1));
                sendRoomMsg({ type: 'cls', role: 'host', cls: selectedCls.p1 });
                updateLobbyUI();
                reset(false);
            }));
            document.querySelectorAll('#clsP2 .choice-btn').forEach((b) => b.addEventListener('click', () => {
                selectedCls.p2 = b.dataset.cls;
                document.querySelectorAll('#clsP2 .choice-btn').forEach((x) => x.classList.toggle('active-p2', x.dataset.cls === selectedCls.p2));
                if (!isHost) sendRoomMsg({ type: 'cls', role: 'guest', cls: selectedCls.p2 });
                updateFriendCard();
                updateLobbyUI();
                reset(false);
            }));
            document.querySelectorAll('#mapSelector .choice-btn').forEach((b) => b.addEventListener('click', () => {
                currentMapKey = b.dataset.map;
                document.querySelectorAll('#mapSelector .choice-btn').forEach((x) => x.classList.toggle('active-mode', x.dataset.map === currentMapKey));
                reset(false);
            }));
            document.getElementById('modeCoop').addEventListener('click', () => {
                mode = 'coop';
                document.getElementById('modeCoop').classList.add('active-mode');
                document.getElementById('modeDuel').classList.remove('active-mode');
                updateFriendCard(); reset(false);
            });
            document.getElementById('modeDuel').addEventListener('click', () => {
                mode = 'duel';
                document.getElementById('modeDuel').classList.add('active-mode');
                document.getElementById('modeCoop').classList.remove('active-mode');
                updateFriendCard(); reset(false);
            });
            document.getElementById('createRoomBtn').addEventListener('click', () => {
                const code = Math.random().toString(36).substring(2, 8).toUpperCase();
                connectRoom(code, true);
            });
            document.getElementById('joinRoomBtn').addEventListener('click', () => {
                connectRoom(document.getElementById('roomCodeInput').value, false);
            });
            document.getElementById('p2JoinBtn').addEventListener('click', () => {
                localP2Joined = !localP2Joined;
                updateFriendCard();
                reset(false);
            });
            document.getElementById('sensSlider').addEventListener('input', (e) => {
                lookSensitivity = parseFloat(e.target.value) || 1.2;
                document.getElementById('sensVal').textContent = ` + "`" + `${lookSensitivity.toFixed(1)}x` + "`" + `;
            });
            document.getElementById('startBtn').addEventListener('click', startMatch);
            document.getElementById('rematchBtn').addEventListener('click', startMatch);
            document.getElementById('restartPauseBtn').addEventListener('click', startMatch);
            document.getElementById('pauseBtn').addEventListener('click', () => { if (state === 'playing') { state = 'paused'; document.getElementById('pauseOverlay').classList.remove('hidden'); } });
            document.getElementById('resumeBtn').addEventListener('click', () => { if (state === 'paused') { state = 'playing'; document.getElementById('pauseOverlay').classList.add('hidden'); } });
            const goMenu = () => {
                state = 'menu';
                document.getElementById('pauseOverlay').classList.add('hidden');
                document.getElementById('endOverlay').classList.add('hidden');
                document.getElementById('menuOverlay').classList.remove('hidden');
                reset(false);
                updateLobbyUI();
            };
            document.getElementById('leaveRoomBtn').addEventListener('click', leaveRoom);
            document.getElementById('menuTopBtn').addEventListener('click', goMenu);
            document.getElementById('menuPauseBtn').addEventListener('click', goMenu);
            document.getElementById('endMenuBtn').addEventListener('click', goMenu);
            document.getElementById('muteBtn').addEventListener('click', (e) => { Sound.muted = !Sound.muted; e.currentTarget.textContent = Sound.muted ? '🔇' : '🔊'; });
            document.getElementById('fsBtn').addEventListener('click', () => {
                const el = document.documentElement;
                if (!document.fullscreenElement && el.requestFullscreen) el.requestFullscreen().catch(() => {});
                else if (document.fullscreenElement && document.exitFullscreen) document.exitFullscreen().catch(() => {});
            });
            document.getElementById('allowPortraitBtn').addEventListener('click', () => document.body.classList.add('allow-portrait'));

            reset(false); updateFriendCard(); updateLobbyUI(); requestAnimationFrame(loop);
        } catch (err) { showError(err); }
    });
    </script>
</body>
</html>
`

type wsClient struct {
	conn io.ReadWriteCloser
	mu   sync.Mutex
	role string
}

func (c *wsClient) writeText(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	frame := makeWSFrame(msg)
	_, err := c.conn.Write(frame)
	return err
}

func makeWSFrame(payload []byte) []byte {
	n := len(payload)
	var hdr []byte
	if n < 126 {
		hdr = []byte{0x81, byte(n)}
	} else if n <= 65535 {
		hdr = make([]byte, 4)
		hdr[0] = 0x81
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
	} else {
		hdr = make([]byte, 10)
		hdr[0] = 0x81
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
	}
	out := make([]byte, len(hdr)+n)
	copy(out, hdr)
	copy(out[len(hdr):], payload)
	return out
}

func readWSFrame(r io.Reader) (opcode byte, payload []byte, err error) {
	var head [2]byte
	if _, err = io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	opcode = head[0] & 0x0F
	masked := (head[1] & 0x80) != 0
	length := uint64(head[1] & 0x7F)
	if length == 126 {
		var ext [2]byte
		if _, err = io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	} else if length == 127 {
		var ext [8]byte
		if _, err = io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > 4*1024*1024 {
		return 0, nil, errors.New("frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err = io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload = make([]byte, length)
	if length > 0 {
		if _, err = io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= mask[i%4]
			}
		}
	}
	return opcode, payload, nil
}

func (extSliceToUint64Stub) _() {}

type extSliceToUint64Stub struct{}

func (binaryHelper) _() {}

type binaryHelper struct{}

func computeAcceptKey(key string) string {
	const guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	h := sha1.New()
	_, _ = h.Write([]byte(key + guid))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

type roomHub struct {
	clients map[*wsClient]bool
}

var (
	roomMu sync.RWMutex
	rooms  = make(map[string]*roomHub)
)

func getRoom(code string) *roomHub {
	roomMu.Lock()
	defer roomMu.Unlock()
	h, ok := rooms[code]
	if !ok {
		h = &roomHub{clients: make(map[*wsClient]bool)}
		rooms[code] = h
	}
	return h
}

func broadcastRoom(code string, sender *wsClient, payload []byte) {
	roomMu.RLock()
	h, ok := rooms[code]
	if !ok {
		roomMu.RUnlock()
		return
	}
	targets := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		if c != sender {
			targets = append(targets, c)
		}
	}
	roomMu.RUnlock()
	for _, c := range targets {
		_ = c.writeText(payload)
	}
}

func handleWS(w http.ResponseWriter, r *http.Request) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "websocket required", http.StatusUpgradeRequired)
		return
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijack unsupported", http.StatusInternalServerError)
		return
	}
	conn, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	accept := computeAcceptKey(key)
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	_, _ = buf.WriteString(resp)
	_ = buf.Flush()

	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("room")))
	if code == "" {
		code = "DEFAULT"
	}
	role := r.URL.Query().Get("role")
	if role == "" {
		role = "guest"
	}

	client := &wsClient{conn: conn, role: role}
	hub := getRoom(code)
	roomMu.Lock()
	hub.clients[client] = true
	roomMu.Unlock()

	defer func() {
		roomMu.Lock()
		delete(hub.clients, client)
		if len(hub.clients) == 0 {
			delete(rooms, code)
		}
		roomMu.Unlock()
		_ = conn.Close()
		leaveMsg := []byte(`{"type":"leave","room":"` + code + `","role":"` + role + `"}`)
		broadcastRoom(code, nil, leaveMsg)
	}()

	for {
		op, payload, err := readWSFrame(buf)
		if err != nil {
			break
		}
		if op == 0x8 {
			break
		}
		if op == 0x9 {
			pong := make([]byte, 2+len(payload))
			pong[0] = 0x8A
			pong[1] = byte(len(payload))
			copy(pong[2:], payload)
			_, _ = conn.Write(pong)
			continue
		}
		if op == 0x1 || op == 0x2 {
			broadcastRoom(code, client, payload)
		}
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/ws", handleWS)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(gameHTML))
	})
	log.Printf("Listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
