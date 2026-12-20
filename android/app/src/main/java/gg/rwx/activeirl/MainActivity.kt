package gg.rwx.activeirl

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Modifier
import androidx.compose.material3.OutlinedSecureTextField
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp

class MainActivity : ComponentActivity() {
	override fun onCreate(savedInstanceState: Bundle?) {
		super.onCreate(savedInstanceState)
		// always dark, never following the system setting
		enableEdgeToEdge(statusBarStyle = SystemBarStyle.dark(0), navigationBarStyle = SystemBarStyle.dark(0))
		setContent {
			MaterialTheme(colorScheme = darkColorScheme()) {
				Surface(Modifier.fillMaxSize()) { ConnectScreen() }
			}
		}
	}
}

/** The scaffold's only screen: connect to activeirld and see raw messages. */
@Composable
fun ConnectScreen() {
	// 10.0.2.2 is the computer running the emulator
	var url by rememberSaveable { mutableStateOf("ws://10.0.2.2:8750/ws") }
	val token = rememberTextFieldState()
	val log = remember { mutableStateListOf<String>() }
	val client = remember { DaemonClient { log.add(0, it) } }
	DisposableEffect(client) { onDispose { client.close() } }

	Column(
		Modifier.safeDrawingPadding().padding(16.dp),
		verticalArrangement = Arrangement.spacedBy(8.dp),
	) {
		Text("ActiveIRL", style = MaterialTheme.typography.headlineMedium)
		OutlinedTextField(url, { url = it }, Modifier.fillMaxWidth(), label = { Text("Daemon URL") }, singleLine = true)
		// hidden so the token does not show up on stream
		OutlinedSecureTextField(token, Modifier.fillMaxWidth(), label = { Text("Token") })
		Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
			Button({ client.connect(url, token.text.toString()) }) { Text("Connect") }
			Button({ client.send("""{"id":"1","type":"status"}""") }) { Text("Status") }
			Button({ client.close(); log.add(0, "closed") }) { Text("Disconnect") }
		}
		LazyColumn { items(log) { Text(it, style = MaterialTheme.typography.bodySmall) } }
	}
}

@Preview(showBackground = true, backgroundColor = 0xFF000000)
@Composable
private fun ConnectScreenPreview() = MaterialTheme(colorScheme = darkColorScheme()) { ConnectScreen() }
