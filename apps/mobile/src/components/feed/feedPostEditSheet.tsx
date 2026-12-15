import { useEffect, useState } from "react";
import { KeyboardAvoidingView, Modal, Platform, Pressable, ScrollView, TextInput, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";

import { postsService } from "@/services/content/posts.service";
import { showToast } from "@/store/toast.store";
import type { Post } from "@/types";
import { Text } from "@/components/ui/text";
import { makeThemedStyles, useTheme } from "@/theme";

export function FeedPostEditSheet({ post, mode, onClose }: { readonly post: Post | null; readonly mode: "edit" | "history" | null; readonly onClose: () => void }) {
  const { colors } = useTheme();
  const styles = useStyles();
  const queryClient = useQueryClient();
  const [text, setText] = useState(post?.text ?? "");
  const [history, setHistory] = useState<readonly { readonly text: string; readonly editedAt: string }[]>([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  useEffect(() => setText(post?.text ?? ""), [post?.id, post?.text, mode]);
  useEffect(() => {
    if (post === null || mode !== "history") return;
    let active = true;
    setLoading(true);
    void postsService.fetchPostEditHistory(post.id).then((rows) => { if (active) setHistory(rows); }).catch(() => { if (active) showToast("Could not load edit history", { tone: "error" }); }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [post?.id, mode]);
  const save = async () => {
    if (post === null || saving || text.trim() === post.text || text.length > 2200) return;
    setSaving(true);
    try {
      const updated = await postsService.editFeedPost(post.id, text);
      queryClient.setQueryData(["post", post.id], updated);
      await Promise.all([queryClient.invalidateQueries({ queryKey: ["feed"] }), queryClient.invalidateQueries({ queryKey: ["clips"] }), queryClient.invalidateQueries({ queryKey: ["users", post.author.id, "posts"] })]);
      showToast("Post updated", { tone: "success" });
      onClose();
    } catch {
      showToast("Could not update post. Refresh and try again.", { tone: "error" });
    } finally {
      setSaving(false);
    }
  };
  return (
    <Modal visible={post !== null && mode !== null} transparent animationType="slide" onRequestClose={onClose}>
      <KeyboardAvoidingView style={styles.scrim} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        <View style={styles.sheet}>
          <View style={styles.header}><Text size={18} weight={700}>{mode === "history" ? "Edit history" : "Edit post"}</Text><Pressable accessibilityRole="button" onPress={onClose}><Text color={colors.primary}>Close</Text></Pressable></View>
          {mode === "edit" ? <>
            <Text size={13} color={colors.textMuted}>Only original feed post text can be edited. Reels are not editable here.</Text>
            <TextInput accessibilityLabel="Post text" multiline maxLength={2200} value={text} onChangeText={setText} style={styles.input} textAlignVertical="top" />
            <Text size={12} color={colors.textMuted}>{text.length}/2200</Text>
            <Pressable accessibilityRole="button" disabled={saving || text.trim() === post?.text} onPress={() => void save()} style={[styles.save, (saving || text.trim() === post?.text) && styles.disabled]}><Text color={colors.white} weight={700}>{saving ? "Saving…" : "Save changes"}</Text></Pressable>
          </> : <>
            <Text size={13} color={colors.textMuted}>Previous versions are available for 30 days after each edit.</Text>
            <ScrollView style={styles.history}>{loading ? <Text>Loading edit history…</Text> : history.length === 0 ? <Text>No previous versions are available.</Text> : history.map((entry) => <View key={`${entry.editedAt}-${entry.text}`} style={styles.entry}><Text size={12} color={colors.textMuted}>{new Date(entry.editedAt).toLocaleString()}</Text><Text>{entry.text || "(No text)"}</Text></View>)}</ScrollView>
          </>}
        </View>
      </KeyboardAvoidingView>
    </Modal>
  );
}

const useStyles = makeThemedStyles((colors) => ({
  scrim: { flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.42)" },
  sheet: { maxHeight: "88%", padding: 20, gap: 14, borderTopLeftRadius: 20, borderTopRightRadius: 20, backgroundColor: colors.surface },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  input: { minHeight: 140, maxHeight: 280, padding: 12, borderWidth: 1, borderColor: colors.divider, borderRadius: 12, color: colors.text, backgroundColor: colors.elevated, fontSize: 16 },
  save: { alignItems: "center", padding: 13, borderRadius: 10, backgroundColor: colors.primary },
  disabled: { opacity: 0.5 },
  history: { maxHeight: 420 },
  entry: { gap: 8, paddingVertical: 14, borderBottomWidth: 1, borderBottomColor: colors.divider },
} as const));
