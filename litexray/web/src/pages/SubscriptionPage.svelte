<script>
  import { onMount } from 'svelte';
  
  let userData = null;
  let loading = true;
  let error = null;
  let theme = 'dark';
  let lang = 'en';
  
  const translations = {
    en: {
      title: 'Your Subscription',
      username: 'Username',
      traffic: 'Traffic Used',
      expires: 'Expires In',
      status: 'Status',
      active: 'Active',
      expired: 'Expired',
      disabled: 'Disabled',
      downloadConfig: 'Download Config',
      copyLink: 'Copy Link',
      clash: 'Clash',
      singbox: 'Sing-Box',
      base64: 'Base64',
      qrCode: 'QR Code',
      devices: 'Registered Devices',
      noDevices: 'No devices registered',
      copied: 'Copied!',
      days: 'days',
      hours: 'hours'
    },
    ru: {
      title: 'Ваша подписка',
      username: 'Имя пользователя',
      traffic: 'Использовано трафика',
      expires: 'Истекает через',
      status: 'Статус',
      active: 'Активен',
      expired: 'Истёк',
      disabled: 'Отключён',
      downloadConfig: 'Скачать конфиг',
      copyLink: 'Копировать ссылку',
      clash: 'Clash',
      singbox: 'Sing-Box',
      base64: 'Base64',
      qrCode: 'QR код',
      devices: 'Зарегистрированные устройства',
      noDevices: 'Нет устройств',
      copied: 'Скопировано!',
      days: 'дней',
      hours: 'часов'
    },
    zh: {
      title: '您的订阅',
      username: '用户名',
      traffic: '已用流量',
      expires: '剩余时间',
      status: '状态',
      active: '活跃',
      expired: '已过期',
      disabled: '已禁用',
      downloadConfig: '下载配置',
      copyLink: '复制链接',
      clash: 'Clash',
      singbox: 'Sing-Box',
      base64: 'Base64',
      qrCode: '二维码',
      devices: '已注册设备',
      noDevices: '无设备',
      copied: '已复制!',
      days: '天',
      hours: '小时'
    }
  };
  
  onMount(async () => {
    const uuid = window.location.pathname.split('/').pop();
    
    try {
      const response = await fetch(`/api/v1/sub/${uuid}/info`, {
        headers: {
          'User-Agent': navigator.userAgent
        }
      });
      
      if (!response.ok) {
        throw new Error('Subscription not found');
      }
      
      userData = await response.json();
      
      // Detect language from browser
      const browserLang = navigator.language.slice(0, 2);
      if (translations[browserLang]) {
        lang = browserLang;
      }
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  });
  
  function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  }
  
  function formatExpiry(expireAt) {
    const now = Date.now() / 1000;
    const diff = expireAt - now;
    
    if (diff <= 0) return translations[lang].expired;
    
    const days = Math.floor(diff / 86400);
    const hours = Math.floor((diff % 86400) / 3600);
    
    if (days > 0) {
      return `${days} ${translations[lang].days}`;
    }
    return `${hours} ${translations[lang].hours}`;
  }
  
  function getStatusColor(status) {
    switch(status) {
      case 'active': return '#10b981';
      case 'expired': return '#ef4444';
      case 'disabled': return '#f59e0b';
      default: return '#6b7280';
    }
  }
  
  function toggleTheme() {
    theme = theme === 'dark' ? 'light' : 'dark';
  }
  
  async function copyToClipboard(text) {
    await navigator.clipboard.writeText(text);
    alert(translations[lang].copied);
  }
  
  function getDownloadUrl(format) {
    const uuid = window.location.pathname.split('/').pop();
    return `/api/v1/sub/${uuid}?format=${format}`;
  }
  
  const t = translations[lang];
</script>

<svelte:head>
  <title>{t.title}</title>
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <style>
    :root {
      --bg-primary: {theme === 'dark' ? '#0f172a' : '#ffffff'};
      --bg-secondary: {theme === 'dark' ? '#1e293b' : '#f1f5f9'};
      --text-primary: {theme === 'dark' ? '#f1f5f9' : '#0f172a'};
      --text-secondary: {theme === 'dark' ? '#94a3b8' : '#64748b'};
      --accent: #3b82f6;
    }
  </style>
</svelte:head>

<div class="container" class:dark={theme === 'dark'}>
  <header>
    <h1>LiteXray</h1>
    <button on:click={toggleTheme} class="theme-toggle">
      {theme === 'dark' ? '☀️' : '🌙'}
    </button>
  </header>
  
  {#if loading}
    <div class="loading">Loading...</div>
  {:else if error}
    <div class="error">{error}</div>
  {:else if userData}
    <div class="card">
      <div class="status-badge" style="background: {getStatusColor(userData.status)}">
        {t[userData.status] || userData.status}
      </div>
      
      <h2>{t.title}</h2>
      
      <div class="info-grid">
        <div class="info-item">
          <label>{t.username}</label>
          <span>{userData.username}</span>
        </div>
        
        <div class="info-item">
          <label>{t.traffic}</label>
          <span>{formatBytes(userData.traffic_used)} / {formatBytes(userData.traffic_limit)}</span>
          <progress value={userData.traffic_used} max={userData.traffic_limit}></progress>
        </div>
        
        <div class="info-item">
          <label>{t.expires}</label>
          <span class="expiry">{formatExpiry(userData.expire_at)}</span>
        </div>
      </div>
    </div>
    
    <div class="card">
      <h3>{t.downloadConfig}</h3>
      <div class="button-grid">
        <a href={getDownloadUrl('clash')} class="btn btn-primary">
          📥 {t.clash}
        </a>
        <a href={getDownloadUrl('singbox')} class="btn btn-primary">
          📥 {t.singbox}
        </a>
        <a href={getDownloadUrl('base64')} class="btn btn-secondary">
          📥 {t.base64}
        </a>
      </div>
      
      <div class="subscription-link">
        <label>Subscription URL</label>
        <div class="copy-row">
          <input type="text" value={window.location.origin}/api/v1/sub/{userData.uuid} readonly />
          <button on:click={() => copyToClipboard(`${window.location.origin}/api/v1/sub/${userData.uuid}`)}>
            {t.copyLink}
          </button>
        </div>
      </div>
    </div>
    
    {#if userData.devices && userData.devices.length > 0}
      <div class="card">
        <h3>{t.devices}</h3>
        <div class="device-list">
          {#each userData.devices as device}
            <div class="device-item">
              <div class="device-info">
                <strong>{device.device_os || 'Unknown OS'}</strong>
                <small>{device.device_model || ''}</small>
              </div>
              <small class="last-seen">Last seen: {new Date(device.last_seen * 1000).toLocaleDateString()}</small>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
  
  <footer>
    <p>Powered by LiteXray Panel</p>
  </footer>
</div>

<style>
  .container {
    min-height: 100vh;
    background: var(--bg-primary);
    color: var(--text-primary);
    padding: 20px;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  }
  
  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    max-width: 600px;
    margin: 0 auto 30px;
  }
  
  h1 {
    font-size: 1.5rem;
    margin: 0;
  }
  
  .theme-toggle {
    background: none;
    border: none;
    font-size: 1.5rem;
    cursor: pointer;
  }
  
  .card {
    background: var(--bg-secondary);
    border-radius: 12px;
    padding: 24px;
    margin-bottom: 20px;
    max-width: 600px;
    margin-left: auto;
    margin-right: auto;
  }
  
  .status-badge {
    display: inline-block;
    padding: 4px 12px;
    border-radius: 20px;
    color: white;
    font-size: 0.875rem;
    font-weight: 600;
    margin-bottom: 16px;
  }
  
  .info-grid {
    display: grid;
    gap: 20px;
    margin-top: 20px;
  }
  
  .info-item label {
    display: block;
    color: var(--text-secondary);
    font-size: 0.875rem;
    margin-bottom: 4px;
  }
  
  .info-item span {
    font-size: 1.125rem;
    font-weight: 500;
  }
  
  progress {
    width: 100%;
    height: 8px;
    border-radius: 4px;
    margin-top: 8px;
  }
  
  .button-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 12px;
    margin: 16px 0;
  }
  
  .btn {
    padding: 12px 16px;
    border-radius: 8px;
    text-decoration: none;
    text-align: center;
    font-weight: 500;
    transition: opacity 0.2s;
  }
  
  .btn:hover {
    opacity: 0.9;
  }
  
  .btn-primary {
    background: var(--accent);
    color: white;
  }
  
  .btn-secondary {
    background: var(--bg-primary);
    color: var(--text-primary);
  }
  
  .subscription-link {
    margin-top: 20px;
  }
  
  .copy-row {
    display: flex;
    gap: 8px;
    margin-top: 8px;
  }
  
  .copy-row input {
    flex: 1;
    padding: 8px 12px;
    border: 1px solid var(--text-secondary);
    border-radius: 6px;
    background: var(--bg-primary);
    color: var(--text-primary);
  }
  
  .copy-row button {
    padding: 8px 16px;
    background: var(--accent);
    color: white;
    border: none;
    border-radius: 6px;
    cursor: pointer;
  }
  
  .device-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .device-item {
    padding: 12px;
    background: var(--bg-primary);
    border-radius: 8px;
  }
  
  .loading, .error {
    text-align: center;
    padding: 40px;
    font-size: 1.25rem;
  }
  
  .error {
    color: #ef4444;
  }
  
  footer {
    text-align: center;
    padding: 40px 20px;
    color: var(--text-secondary);
    font-size: 0.875rem;
  }
</style>
