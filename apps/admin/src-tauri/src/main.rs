#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use tauri::Manager;

#[cfg(feature = "staging-hosted")]
fn staging_navigation_allowed(url: &tauri::Url) -> bool {
    url.scheme() == "https"
        && url.username().is_empty()
        && url.password().is_none()
        && url.port().is_none()
        && matches!(url.host_str(), Some("admin.staging.nantty.com" | "auth.staging.nantty.com"))
}

fn main() {
    tauri::Builder::default()
        .setup(|app| {
            #[cfg(feature = "staging-hosted")]
            {
                let url = "https://admin.staging.nantty.com".parse()?;
                tauri::WebviewWindowBuilder::new(app, "main", tauri::WebviewUrl::External(url))
                    .title("Nantty Admin Staging")
                    .inner_size(1440.0, 960.0)
                    .min_inner_size(1024.0, 720.0)
                    .on_navigation(staging_navigation_allowed)
                    .on_new_window(|_, _| tauri::webview::NewWindowResponse::Deny)
                    .build()?;
            }
            let icon = tauri::image::Image::from_bytes(include_bytes!("../icons/icon.png"))?;
            if let Some(window) = app.get_webview_window("main") {
                window.set_icon(icon)?;
            }
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("failed to run Nantty Admin desktop client");
}

#[cfg(all(test, feature = "staging-hosted"))]
mod tests {
    use super::staging_navigation_allowed;

    #[test]
    fn restricts_navigation_to_staging_identity_and_admin() {
        for url in ["https://admin.staging.nantty.com/login", "https://auth.staging.nantty.com/"] {
            assert!(staging_navigation_allowed(&url.parse().unwrap()));
        }
        for url in [
            "http://admin.staging.nantty.com/",
            "https://admin.staging.nantty.com.attacker.test/",
            "https://admin.staging.nantty.com@attacker.test/",
            "https://user@admin.staging.nantty.com/",
            "https://admin.staging.nantty.com:8443/",
            "https://admin.nantty.com/",
        ] {
            assert!(!staging_navigation_allowed(&url.parse().unwrap()));
        }
    }
}
