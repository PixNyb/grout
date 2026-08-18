package romm

const (
	endpointHeartbeat = "/api/heartbeat"
	endpointConfig    = "/api/config"

	endpointPlatforms           = "/api/platforms"
	endpointPlatformByID        = "/api/platforms/%d"
	endpointPlatformIdentifiers = "/api/platforms/identifiers"

	endpointRoms           = "/api/roms"
	endpointRomByID        = "/api/roms/%d"
	endpointRomsByHash     = "/api/roms/by-hash"
	endpointRomIdentifiers = "/api/roms/identifiers"

	endpointCollections           = "/api/collections"
	endpointCollectionByID        = "/api/collections/%d"
	endpointSmartCollections      = "/api/collections/smart"
	endpointVirtualCollections    = "/api/collections/virtual"
	endpointCollectionIdentifiers = "/api/collections/identifiers"

	endpointFirmware            = "/api/firmware"
	endpointFirmwareIdentifiers = "/api/firmware/identifiers"

	endpointSaves          = "/api/saves"
	endpointSaveByID       = "/api/saves/%d"
	endpointSaveSummary    = "/api/saves/summary"
	endpointSaveContent    = "/api/saves/%d/content"
	endpointSaveDownloaded = "/api/saves/%d/downloaded"

	endpointDevices    = "/api/devices"
	endpointDeviceByID = "/api/devices/%s"

	endpointSyncNegotiate       = "/api/sync/negotiate"
	endpointSyncSessionComplete = "/api/sync/sessions/%d/complete"

	endpointTokenExchange = "/api/client-tokens/exchange"
	endpointCurrentUser   = "/api/users/me"

	endpointDeviceAuthInit  = "/api/auth/device/init"
	endpointDeviceAuthToken = "/api/auth/device/token"

	// Since RomM Doesn't send all of the art types in the API, we have to hardcode the endpoints for each type of art for now.
	// Let's hope this is solved in the future.
	endpointAssetBox2D           = "/assets/romm/resources/roms/%d/%d/box2d/box2d.png"
	endpointAssetBox2DSide       = "/assets/romm/resources/roms/%d/%d/box2d_side/box2d_side.png"
	endpointAssetBox2DBack       = "/assets/romm/resources/roms/%d/%d/box2d_back/box2d_back.png"
	endpointAssetBox3D           = "/assets/romm/resources/roms/%d/%d/box3d/box3d.png"
	endpointAssetMixImage        = "/assets/romm/resources/roms/%d/%d/miximage/miximage.png"
	endpointAssetMixImageV2      = "/assets/romm/resources/roms/%d/%d/miximage_v2/miximage_v2.png"
	endpointAssetPhysical        = "/assets/romm/resources/roms/%d/%d/physical/physical.png"
	endpointAssetScreenshot      = "/assets/romm/resources/roms/%d/%d/screenshot/screenshot.png"
	endpointAssetTitleScreen     = "/assets/romm/resources/roms/%d/%d/title_screen/title_screen.png"
	endpointAssetMarquee         = "/assets/romm/resources/roms/%d/%d/marquee/marquee.png"
	endpointAssetLogo            = "/assets/romm/resources/roms/%d/%d/logo/logo.png"
	endpointAssetBezel           = "/assets/romm/resources/roms/%d/%d/bezel/bezel.png"
	endpointAssetVideo           = "/assets/romm/resources/roms/%d/%d/video/video.png"
	endpointAssetVideoNormalized = "/assets/romm/resources/roms/%d/%d/video_normalized/video-normalized.mp4"

	endpointAssetManual = "/assets/romm/resources/roms/%d/%d/manual/%d.pdf"
)
