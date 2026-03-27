<script>
    import { FetchAndCheck, UseServer, ExportSubscription, SetUpdateInterval, SetupVPS  } from '../wailsjs/go/main/App.js'
    import { EventsOn } from '../wailsjs/runtime/runtime.js'
    import 'flag-icons/css/flag-icons.min.css'

    let servers = []
    let loading = false
    let selectedAddress = null
    let exportFilter = "top100"
    let updateInterval = 8
    let activeTab = "servers" // "servers" или "vps"

    let vpsHost = ""
    let vpsPort = 22
    let vpsUser = "root"
    let vpsPassword = ""
    let vpsLoading = false
    let vpsLink = ""

    EventsOn("security-updated", (updatedServer) => {
        servers = servers.map(s =>
            s.address === updatedServer.address && s.port === updatedServer.port
                ? updatedServer
                : s
        )
        // пересортируем — проверенные TLS наверх, потом по латентности
        servers = servers.sort((a, b) => {
            if (a.tls_verified !== b.tls_verified) {
                return b.tls_verified - a.tls_verified // проверенные наверх
            }
            return a.latency_ms - b.latency_ms // потом по пингу
        })
    })

    EventsOn("servers-updated", (newServers) => {
        servers = newServers
    })

    function fetchServers() {
        loading = true
        servers = []
        FetchAndCheck().then(result => {
            servers = result
            loading = false
        })
    }

    function useServer(server) {
        selectedAddress = server.address + ":" + server.port
        UseServer(server).catch(err => {
            console.error(err)
        })
    }


    function exportSub() {
        let filterType = "top"
        let limit = 100

        if (exportFilter === "top500") { limit = 500 }
        else if (exportFilter === "all") { limit = 0 }
        else if (exportFilter === "safe") { filterType = "safe"; limit = 0 }
        else if (exportFilter === "tls") { filterType = "tls"; limit = 0 }

        ExportSubscription(filterType, limit).then(result => {
            navigator.clipboard.writeText(result)
            alert(`✅ Скопировано!`)
        })
    }

    function setupVPS() {
        vpsLoading = true
        vpsLink = ""
        SetupVPS(vpsHost, vpsPort, vpsUser, vpsPassword).then(link => {
            vpsLink = link
            navigator.clipboard.writeText(link)
            vpsLoading = false
        }).catch(err => {
            alert("Ошибка: " + err)
            vpsLoading = false
        })
    }
</script>

<main>
    <h1>V2Ray Tool</h1>
    <div class="tabs">
        <button class:active={activeTab === "servers"} on:click={() => activeTab = "servers"}>
            🔍 Серверы
        </button>
        <button class:active={activeTab === "vps"} on:click={() => activeTab = "vps"}>
            🖥️ Мой VPS
        </button>
    </div>

    {#if activeTab === "vps"}
        <div class="vps-form">
            <input bind:value={vpsHost} placeholder="IP адрес VPS" />
            <input bind:value={vpsPort} type="number" placeholder="Порт SSH (22)" />
            <input bind:value={vpsUser} placeholder="Пользователь (root)" />
            <input bind:value={vpsPassword} type="password" placeholder="Пароль" />
            <button on:click={setupVPS} disabled={vpsLoading}>
                {vpsLoading ? "⏳ Настройка..." : "🚀 Установить V2Ray"}
            </button>
            {#if vpsLink}
                <p class="vps-link">✅ Готово! Ссылка скопирована в буфер</p>
            {/if}
        </div>
    {/if}
    {#if activeTab === "servers"}
        <div class="buttons">
            <button on:click={fetchServers} disabled={loading}>
                {loading ? "⏳ Поиск..." : "🔍 Найти серверы"}
            </button>
        </div>
        <div class="settings">
            <span>🔄 Автообновление:</span>
            <select bind:value={updateInterval} on:change={() => SetUpdateInterval(updateInterval)}>
                <option value={1}>Каждый час</option>
                <option value={4}>Каждые 4 часа</option>
                <option value={8}>Каждые 8 часов</option>
                <option value={24}>Раз в сутки</option>
            </select>
        </div>
        {#if servers.length > 0}
            <div class="export-box">
                <select bind:value={exportFilter}>
                    <option value="top100">Топ 100 по пингу</option>
                    <option value="top500">Топ 500 по пингу</option>
                    <option value="all">Все серверы</option>
                    <option value="safe">Только 🟢 (score ≥ 60)</option>
                    <option value="tls">Только 🔒✅ (TLS verified)</option>
                </select>
                <button class="btn-export" on:click={exportSub}>
                    📋 Копировать subscription link
                </button>
            </div>
        {/if}
        {#if servers.length > 0}
            <p>{servers.length} серверов найдено</p>
            <div class="list">
                {#each servers as server}
                    <div class="card" class:unverified={server.tls && !server.tls_verified}>
                        <div class="info">
                            <span class="protocol">{server.protocol}</span>
                            <span class="address">{server.address}:{server.port}</span>
                            {#if server.flag}
                                <span class="fi fi-{server.flag.toLowerCase()}"></span>
                            {/if}
                            {#if server.tls}
                                <span title={server.tls_verified ? "TLS проверен ✅" : "TLS не проверен ⏳"}>
                                    {server.tls_verified ? '🔒✅' : '🔒⏳'}
                                </span>
                            {/if}
                        </div>
                        <div class="meta">
                            <span class="security" title="Безопасность: {server.security}/100&#10;Протокол: {server.protocol}&#10;TLS: {server.tls ? 'да' : 'нет'}&#10;Транспорт: {server.network}"
                                  style="color: {server.security >= 60 ? '#4ecca3' : server.security >= 30 ? '#f5a623' : '#e94560'}">
                                    {"Оценка безопасности:"}
                                    {server.security >= 60 ? '🟢' : server.security >= 30 ? '🟡' : '🔴'} {server.security}
                            </span>
                            <span class="ping">{server.latency_ms}ms</span>
                            <button class="use-btn" on:click={() => useServer(server)}>
                                {selectedAddress === server.address + ":" + server.port ? "✓ Выбран" : "Использовать"}
                            </button>
                        </div>
                        {#if selectedAddress === server.address + ":" + server.port}
                            <p class="saved">✅ config.json сохранён</p>
                        {/if}
                    </div>
                {/each}
            </div>
        {/if}
    {/if}
</main>

<style>
    main {
        padding: 20px;
        font-family: sans-serif;
        background: #1a1a2e;
        color: #eee;
        min-height: 100vh;
    }
    h1 { text-align: center; color: #e94560; }
    button {
        padding: 10px 30px;
        background: #e94560;
        color: white;
        border: none;
        border-radius: 6px;
        cursor: pointer;
        font-size: 16px;
    }
    button:disabled { opacity: 0.6; cursor: not-allowed; }
    .list { display: flex; flex-direction: column; gap: 8px; }
    .card {
        display: flex;
        justify-content: space-between;
        align-items: center;
        background: #16213e;
        padding: 12px 16px;
        border-radius: 8px;
        border: 1px solid #0f3460;
    }
    .meta {
        display: flex;
        align-items: center;
        gap: 12px;
    }
    .card.unverified {
        opacity: 0.6;
    }
    .protocol {
        background: #0f3460;
        padding: 2px 8px;
        border-radius: 4px;
        font-size: 12px;
        margin-right: 10px;
    }
    .ping { color: #4ecca3; margin-right: 12px; }
    .use-btn {
        display: inline;
        margin: 0;
        padding: 6px 14px;
        font-size: 13px;
    }
    .buttons {
        display: flex;
        justify-content: center;
        margin-bottom: 16px;
    }
    .saved {
        font-size: 12px;
        color: #4ecca3;
        margin: 4px 0 0 0;
    }

    .btn-export {
        background: #0f3460;
        margin: 0 auto 16px;
        display: block;
    }

    .export-box {
        display: flex;
        gap: 10px;
        justify-content: center;
        align-items: center;
        margin-bottom: 16px;
    }
    select {
        padding: 10px;
        background: #16213e;
        color: #eee;
        border: 1px solid #0f3460;
        border-radius: 6px;
        font-size: 14px;
    }
    .fi {
        width: 20px;
        height: 15px;
        display: inline-block;
        margin-right: 6px;
    }
    .settings {
        position: fixed;
        top: 12px;
        right: 12px;
        display: flex;
        align-items: center;
        gap: 8px;
        font-size: 12px;
        color: #aaa;
        background: #16213e;
        padding: 6px 10px;
        border-radius: 6px;
        border: 1px solid #0f3460;
    }
    .tabs {
        display: flex;
        gap: 8px;
        justify-content: center;
        margin-bottom: 20px;
    }
    .tabs button.active {
        background: #4ecca3;
        color: #1a1a2e;
    }
    .vps-form {
        max-width: 400px;
        margin: 0 auto;
        display: flex;
        flex-direction: column;
        gap: 10px;
    }
    .vps-form input {
        padding: 10px;
        background: #16213e;
        color: #eee;
        border: 1px solid #0f3460;
        border-radius: 6px;
        font-size: 14px;
    }
    .vps-link {
        color: #4ecca3;
        text-align: center;
    }

</style>