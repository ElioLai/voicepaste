package com.agentos.voicepaste

import android.content.Context
import android.net.wifi.WifiManager
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.OutputStreamWriter
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.HttpURLConnection
import java.net.InetAddress
import java.net.SocketTimeoutException
import java.net.URL

private const val PREFS = "voicepaste"
private const val DISCOVERY_REQUEST = "VOICEPASTE_DISCOVER_V1"
private const val DISCOVERY_RESPONSE = "VOICEPASTE_RECEIVER_V1"
private const val DEFAULT_PORT = "8765"

private data class DiscoveryResult(
    val host: String,
    val port: String,
    val message: String
)

private data class DiscoveryScanResult(
    val candidates: List<CandidateReceiver>,
    val error: String? = null
)

private data class CandidateReceiver(
    val host: String,
    val port: String,
    val label: String
)

private data class ConnectionTestResult(
    val ok: Boolean,
    val message: String
)

private data class SendResult(
    val message: String,
    val retryable: Boolean = false
)

private val AppBackground = Color(0xFFF4F8FF)
private val AppSurface = Color(0xFFFFFFFF)
private val AppPrimary = Color(0xFF0078D4)
private val AppPrimaryDark = Color(0xFF005A9E)
private val AppAccent = Color(0xFF00A4EF)
private val AppMuted = Color(0xFF5F6F83)
private val AppDanger = Color(0xFFC8524A)
private val AppColorScheme = lightColorScheme(
    primary = AppPrimary,
    onPrimary = Color.White,
    primaryContainer = Color(0xFFD7EBFF),
    onPrimaryContainer = Color(0xFF003A66),
    secondary = AppAccent,
    onSecondary = Color.White,
    background = AppBackground,
    onBackground = Color(0xFF1F2937),
    surface = AppSurface,
    onSurface = Color(0xFF1F2937),
    surfaceVariant = Color(0xFFEAF4FF),
    onSurfaceVariant = AppMuted,
    outline = Color(0xFF8ABCE8),
    error = AppDanger
)

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val prefs = getSharedPreferences(PREFS, Context.MODE_PRIVATE)
        setContent {
            VoicePasteApp(
                initialHost = prefs.getString("host", "") ?: "",
                initialPort = prefs.getString("port", "8765") ?: "8765",
                initialToken = prefs.getString("token", "") ?: "",
                initialAutoPaste = prefs.getBoolean("autoPaste", true),
                initialSuffix = prefs.getString("suffix", "none") ?: "none",
                onSave = { host, port, token, autoPaste, suffix ->
                    prefs.edit()
                        .putString("host", host.trim())
                        .putString("port", port.trim())
                        .putString("token", token.trim())
                        .putBoolean("autoPaste", autoPaste)
                        .putString("suffix", suffix)
                        .apply()
                }
            )
        }
    }
}

@Composable
private fun VoicePasteApp(
    initialHost: String,
    initialPort: String,
    initialToken: String,
    initialAutoPaste: Boolean,
    initialSuffix: String,
    onSave: (String, String, String, Boolean, String) -> Unit
) {
    var host by remember { mutableStateOf(initialHost) }
    var port by remember { mutableStateOf(initialPort) }
    var token by remember { mutableStateOf(initialToken) }
    var autoPaste by remember { mutableStateOf(initialAutoPaste) }
    var suffix by remember { mutableStateOf(initialSuffix) }
    var text by remember { mutableStateOf("") }
    var status by remember { mutableStateOf("待发送") }
    var sending by remember { mutableStateOf(false) }
    var discovering by remember { mutableStateOf(false) }
    var testing by remember { mutableStateOf(false) }
    var showSettings by remember { mutableStateOf(initialHost.isBlank() || initialToken.isBlank()) }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val inputFocusRequester = remember { FocusRequester() }
    val keyboardController = LocalSoftwareKeyboardController.current

    LaunchedEffect(showSettings) {
        if (!showSettings) {
            delay(250)
            try {
                inputFocusRequester.requestFocus()
                keyboardController?.show()
            } catch (e: Exception) {}
        }
    }

    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        if (!showSettings) {
            scope.launch {
                delay(250)
                try {
                    inputFocusRequester.requestFocus()
                    keyboardController?.show()
                } catch (e: Exception) {}
            }
        }
    }

    fun saveCurrent() {
        onSave(host, port, token, autoPaste, suffix)
    }

    fun sendCurrent(clearAfterSend: Boolean) {
        if (text.isBlank() || sending) return
        saveCurrent()
        sending = true
        status = "发送中..."
        scope.launch {
            val currentText = text
            var result = sendPaste(host, port, token, currentText, suffix, autoPaste)
            if (result.retryable) {
                status = "连接失败，正在自动查找..."
                val discovery = discoverReceiver(context, port, token)
                if (discovery.host.isNotBlank()) {
                    host = discovery.host
                    port = discovery.port
                    onSave(host, port, token, autoPaste, suffix)
                    status = "已更新 Windows IP，正在重试..."
                    result = sendPaste(host, port, token, currentText, suffix, autoPaste)
                    if (result.message == "已发送") {
                        result = result.copy(message = "已自动更新 IP 并发送")
                    }
                } else {
                    result = SendResult("${result.message}；${discovery.message}")
                }
            }
            sending = false
            status = result.message
            if (clearAfterSend && (result.message == "已发送" || result.message == "已自动更新 IP 并发送")) {
                text = ""
            }
        }
    }

    MaterialTheme(colorScheme = AppColorScheme) {
        Surface(modifier = Modifier.fillMaxSize(), color = AppBackground) {
            if (showSettings) {
                // ── 设置界面（独立全屏页面） ──
                val scrollState = rememberScrollState()
                Scaffold(
                    containerColor = AppBackground,
                    topBar = {
                        SettingsTopBar(onBack = {
                            saveCurrent()
                            status = "设置已保存"
                            showSettings = false
                        })
                    }
                ) { padding ->
                    Column(
                        modifier = Modifier
                            .padding(padding)
                            .fillMaxSize()
                            .verticalScroll(scrollState)
                            .imePadding(),
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        SettingsCard(
                            host = host,
                            port = port,
                            token = token,
                            autoPaste = autoPaste,
                            suffix = suffix,
                            discovering = discovering,
                            testing = testing,
                            status = status,
                            onHostChange = { host = it.trim() },
                            onPortChange = { port = it.trim() },
                            onTokenChange = { token = it.trim() },
                            onAutoPasteChange = {
                                autoPaste = it
                                saveCurrent()
                            },
                            onSuffixChange = {
                                suffix = it
                                saveCurrent()
                            },
                            onFind = {
                                discovering = true
                                status = "正在查找接收器..."
                                scope.launch {
                                    val result = discoverReceiver(context, port, token)
                                    discovering = false
                                    if (result.host.isNotBlank()) {
                                        host = result.host
                                        port = result.port
                                        saveCurrent()
                                    }
                                    status = result.message
                                }
                            },
                            onTest = {
                                saveCurrent()
                                testing = true
                                status = "正在测试连接..."
                                scope.launch {
                                    status = testConnection(host, port, token)
                                    testing = false
                                }
                            },
                            onSave = {
                                saveCurrent()
                                status = "设置已保存"
                                showSettings = false
                            }
                        )
                    }
                }
            } else {
                // ── 主界面（顶栏 + 输入框 + 底部按钮） ──
                Scaffold(
                    containerColor = AppBackground,
                    topBar = {
                        MainTopBar(onOpenSettings = { showSettings = true })
                    },
                    bottomBar = {
                        SendBar(
                            text = text,
                            sending = sending,
                            status = status,
                            onSend = { sendCurrent(clearAfterSend = false) },
                            onSendAndClear = { sendCurrent(clearAfterSend = true) },
                            onClear = {
                                text = ""
                                status = "已清空"
                            }
                        )
                    }
                ) { padding ->
                    Column(
                        modifier = Modifier
                            .padding(padding)
                            .fillMaxSize()
                    ) {
                        OutlinedTextField(
                            value = text,
                            onValueChange = { text = it },
                            label = { Text("语音输入内容") },
                            placeholder = { Text("点这里，用豆包或系统语音输入。确认文字后点底部发送。") },
                            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Send),
                            keyboardActions = KeyboardActions(onSend = { sendCurrent(clearAfterSend = true) }),
                            modifier = Modifier
                                .padding(horizontal = 14.dp)
                                .focusRequester(inputFocusRequester)
                                .fillMaxWidth()
                                .weight(1f)
                        )
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun MainTopBar(onOpenSettings: () -> Unit) {
    TopAppBar(
        title = {
            Column {
                Text("语贴", color = Color.White, fontWeight = FontWeight.Bold)
                Text("手机语音输入到 Windows", color = Color(0xFFEAF4FF), style = MaterialTheme.typography.labelMedium)
            }
        },
        actions = {
            TextButton(onClick = onOpenSettings) {
                Text("设置", color = AppAccent)
            }
        },
        colors = TopAppBarDefaults.topAppBarColors(containerColor = AppPrimaryDark)
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SettingsTopBar(onBack: () -> Unit) {
    TopAppBar(
        title = {
            Text("设置", color = Color.White, fontWeight = FontWeight.Bold)
        },
        actions = {
            TextButton(onClick = onBack) {
                Text("完成", color = AppAccent)
            }
        },
        colors = TopAppBarDefaults.topAppBarColors(containerColor = AppPrimaryDark)
    )
}

@Composable
private fun SettingsCard(
    host: String,
    port: String,
    token: String,
    autoPaste: Boolean,
    suffix: String,
    discovering: Boolean,
    testing: Boolean,
    status: String,
    onHostChange: (String) -> Unit,
    onPortChange: (String) -> Unit,
    onTokenChange: (String) -> Unit,
    onAutoPasteChange: (Boolean) -> Unit,
    onSuffixChange: (String) -> Unit,
    onFind: () -> Unit,
    onTest: () -> Unit,
    onSave: () -> Unit
) {
    Card(
        shape = RoundedCornerShape(8.dp),
        colors = CardDefaults.cardColors(containerColor = AppSurface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
        modifier = Modifier
            .padding(horizontal = 14.dp, vertical = 10.dp)
            .fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(14.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Text("连接设置", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = host,
                    onValueChange = onHostChange,
                    label = { Text("Windows IP") },
                    singleLine = true,
                    modifier = Modifier.weight(1f)
                )
                OutlinedTextField(
                    value = port,
                    onValueChange = onPortChange,
                    label = { Text("端口") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    modifier = Modifier.weight(0.45f)
                )
            }
            OutlinedTextField(
                value = token,
                onValueChange = onTokenChange,
                label = { Text("Token") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth()
            )
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
                modifier = Modifier.fillMaxWidth()
            ) {
                Column {
                    Text("自动粘贴到 Windows")
                    Text("关闭后只写入剪贴板", color = AppMuted, style = MaterialTheme.typography.bodySmall)
                }
                Switch(checked = autoPaste, onCheckedChange = onAutoPasteChange)
            }
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("内容结尾追加", style = MaterialTheme.typography.bodyMedium)
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    listOf("none" to "无", "space" to "空格", "newline" to "换行").forEach { (value, label) ->
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            RadioButton(selected = suffix == value, onClick = { onSuffixChange(value) })
                            Text(label, style = MaterialTheme.typography.bodySmall)
                        }
                    }
                }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedButton(
                    enabled = !discovering,
                    onClick = onFind,
                    modifier = Modifier.weight(1f)
                ) {
                    Text(if (discovering) "查找中" else "查找")
                }
                OutlinedButton(
                    enabled = !testing && !discovering,
                    onClick = onTest,
                    modifier = Modifier.weight(1f)
                ) {
                    Text(if (testing) "测试中" else "测试")
                }
                Button(
                    onClick = onSave,
                    modifier = Modifier.weight(1f),
                    colors = ButtonDefaults.buttonColors(containerColor = AppPrimary)
                ) {
                    Text("保存")
                }
            }
            // 状态反馈
            if (status.isNotBlank()) {
                Text(
                    status,
                    color = statusColor(status),
                    style = MaterialTheme.typography.bodySmall,
                    modifier = Modifier.padding(top = 4.dp)
                )
            }
        }
    }
}

@Composable
private fun SendBar(
    text: String,
    sending: Boolean,
    status: String,
    onSend: () -> Unit,
    onSendAndClear: () -> Unit,
    onClear: () -> Unit
) {
    Surface(
        color = AppSurface,
        tonalElevation = 3.dp,
        shadowElevation = 4.dp,
        modifier = Modifier
            .fillMaxWidth()
            .imePadding()
            .navigationBarsPadding()
    ) {
        Column(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Text(
                status,
                color = statusColor(status),
                style = MaterialTheme.typography.bodySmall,
                modifier = Modifier.padding(start = 4.dp)
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TextButton(onClick = onClear, enabled = text.isNotBlank()) {
                    Text("清空")
                }
                OutlinedButton(
                    onClick = onSend,
                    enabled = !sending && text.isNotBlank(),
                    modifier = Modifier.weight(1f)
                ) {
                    Text(if (sending) "发送中" else "仅发送")
                }
                Button(
                    onClick = onSendAndClear,
                    enabled = !sending && text.isNotBlank(),
                    modifier = Modifier.weight(1f),
                    colors = ButtonDefaults.buttonColors(containerColor = AppPrimary)
                ) {
                    Text(if (sending) "发送中" else "发送并清空")
                }
            }
        }
    }
}

private fun statusColor(status: String): Color = when {
    status.contains("失败") || status.contains("拒绝") || status.contains("缺少") || status.contains("未配置") -> AppDanger
    status.contains("OK") || status.contains("已发送") || status.contains("找到") || status.contains("保存") -> AppPrimary
    else -> AppMuted
}

private suspend fun testConnection(host: String, port: String, token: String): String = withContext(Dispatchers.IO) {
    testConnectionDetailed(host, port, token).message
}

private fun testConnectionDetailed(host: String, port: String, token: String): ConnectionTestResult {
    val cleanHost = host.trim()
    val cleanPort = port.trim().ifEmpty { DEFAULT_PORT }
    if (cleanHost.isBlank()) return ConnectionTestResult(false, "缺少 Windows IP")

    try {
        val healthUrl = URL("http://$cleanHost:$cleanPort/health")
        val healthConn = (healthUrl.openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 2500
            readTimeout = 2500
        }
        val healthCode = healthConn.responseCode
        healthConn.disconnect()
        if (healthCode !in 200..299) return ConnectionTestResult(false, "接收端可访问但状态异常：HTTP $healthCode")

        var receiverVersion = ""
        try {
            val infoUrl = URL("http://$cleanHost:$cleanPort/info")
            val infoConn = (infoUrl.openConnection() as HttpURLConnection).apply {
                requestMethod = "GET"
                connectTimeout = 2500
                readTimeout = 2500
            }
            if (infoConn.responseCode in 200..299) {
                val body = infoConn.inputStream.bufferedReader(Charsets.UTF_8).use { it.readText() }
                receiverVersion = JSONObject(body).optString("version")
            }
            infoConn.disconnect()
        } catch (_: Exception) {
            receiverVersion = ""
        }

        val cleanToken = token.trim()
        if (cleanToken.isBlank()) return ConnectionTestResult(false, "已连接到电脑；Token 为空，请填写电脑端显示的 Token")

        val authUrl = URL("http://$cleanHost:$cleanPort/auth-check")
        val authConn = (authUrl.openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 2500
            readTimeout = 2500
            setRequestProperty("Authorization", "Bearer $cleanToken")
        }
        val authCode = authConn.responseCode
        authConn.disconnect()
        return when (authCode) {
            in 200..299 -> if (receiverVersion.isNotBlank()) {
                ConnectionTestResult(true, "Receiver $receiverVersion and token OK")
            } else {
                ConnectionTestResult(true, "Receiver and token OK")
            }
            HttpURLConnection.HTTP_UNAUTHORIZED -> ConnectionTestResult(false, "已连接到电脑，但 Token 不对；请复制电脑端最新 Token")
            else -> ConnectionTestResult(false, "已连接到电脑，但 Token 测试失败：HTTP $authCode")
        }
    } catch (e: Exception) {
        return ConnectionTestResult(false, "无法连接电脑 HTTP 服务：${e.message ?: e::class.java.simpleName}；查找成功但测试失败时，通常是防火墙或电脑端接收服务未启动")
    }
}

private suspend fun discoverReceiver(context: Context, port: String, token: String = ""): DiscoveryResult = withContext(Dispatchers.IO) {
    val scan = discoverReceiverCandidates(context, port)
    val candidates = scan.candidates
    if (candidates.isEmpty()) {
        val message = scan.error?.let { "查找异常：$it" } ?: "未找到接收器"
        return@withContext DiscoveryResult("", port, message)
    }

    val cleanToken = token.trim()
    if (cleanToken.isBlank()) {
        val first = candidates.first()
        return@withContext DiscoveryResult(first.host, first.port, "找到 ${first.label}：${first.host}:${first.port}；Token 为空，未验证")
    }

    val failures = mutableListOf<String>()
    for (candidate in candidates) {
        val test = testConnectionDetailed(candidate.host, candidate.port, cleanToken)
        if (test.ok) {
            val extra = if (candidates.size > 1) "，已从 ${candidates.size} 个候选中选中可用地址" else ""
            return@withContext DiscoveryResult(candidate.host, candidate.port, "找到并验证 ${candidate.label}：${candidate.host}:${candidate.port}$extra")
        }
        failures += "${candidate.host}:${candidate.port} ${test.message}"
    }

    val first = candidates.first()
    DiscoveryResult(
        first.host,
        first.port,
        "找到 ${candidates.size} 个候选，但没有通过测试；已填入第一个 ${first.host}:${first.port}。${failures.firstOrNull().orEmpty()}"
    )
}

private fun discoverReceiverCandidates(context: Context, port: String): DiscoveryScanResult {
    val cleanPort = port.trim().toIntOrNull() ?: DEFAULT_PORT.toInt()
    val candidates = linkedMapOf<String, CandidateReceiver>()
    var multicastLock: WifiManager.MulticastLock? = null
    try {
        val wifi = context.applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager
        multicastLock = wifi?.createMulticastLock("voicepaste-discovery")?.apply {
            setReferenceCounted(false)
            acquire()
        }
        DatagramSocket().use { socket ->
            socket.broadcast = true
            socket.soTimeout = 650

            val request = DISCOVERY_REQUEST.toByteArray(Charsets.UTF_8)
            val requestPacket = DatagramPacket(
                request,
                request.size,
                InetAddress.getByName("255.255.255.255"),
                cleanPort
            )
            socket.send(requestPacket)

            val deadline = System.currentTimeMillis() + 2600
            while (System.currentTimeMillis() < deadline) {
                try {
                    val responseBuffer = ByteArray(1024)
                    val responsePacket = DatagramPacket(responseBuffer, responseBuffer.size)
                    socket.receive(responsePacket)

                    val body = String(
                        responsePacket.data,
                        responsePacket.offset,
                        responsePacket.length,
                        Charsets.UTF_8
                    )
                    val json = JSONObject(body)
                    if (json.optString("type") != DISCOVERY_RESPONSE) {
                        continue
                    }
                    val foundHost = responsePacket.address.hostAddress ?: continue
                    val foundPort = json.optInt("port", cleanPort).toString()
                    val name = json.optString("hostname").ifBlank { json.optString("name", "receiver") }
                    val version = json.optString("version")
                    val label = if (version.isNotBlank()) "$name $version" else name
                    candidates["$foundHost:$foundPort"] = CandidateReceiver(foundHost, foundPort, label)
                } catch (_: SocketTimeoutException) {
                    continue
                }
            }
        }
    } catch (e: Exception) {
        val reason = e.message?.takeIf { it.isNotBlank() } ?: e::class.java.simpleName
        return DiscoveryScanResult(emptyList(), reason)
    } finally {
        multicastLock?.let { lock ->
            if (lock.isHeld) lock.release()
        }
    }
    return DiscoveryScanResult(candidates.values.toList())
}

private suspend fun sendPaste(
    host: String,
    port: String,
    token: String,
    text: String,
    suffix: String,
    autoPaste: Boolean
): SendResult = withContext(Dispatchers.IO) {
    val cleanHost = host.trim()
    val cleanPort = port.trim().ifEmpty { "8765" }
    if (cleanHost.isBlank()) return@withContext SendResult("缺少 Windows IP", retryable = true)

    try {
        val url = URL("http://$cleanHost:$cleanPort/paste")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            connectTimeout = 3000
            readTimeout = 5000
            doOutput = true
            setRequestProperty("Content-Type", "application/json; charset=utf-8")
            if (token.isNotBlank()) {
                setRequestProperty("Authorization", "Bearer ${token.trim()}")
            }
        }
        val body = JSONObject()
            .put("text", text)
            .put("suffix", suffix)
            .put("paste", autoPaste)
            .toString()
        OutputStreamWriter(conn.outputStream, Charsets.UTF_8).use { it.write(body) }
        val code = conn.responseCode
        conn.disconnect()
        if (code in 200..299) SendResult("已发送") else SendResult("发送失败：HTTP $code")
    } catch (e: Exception) {
        SendResult("发送失败：${e.message ?: e::class.java.simpleName}", retryable = true)
    }
}
