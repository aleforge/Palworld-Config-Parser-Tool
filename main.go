package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// Version of the program
const Version = "v1.0.23"

func main() {
	fmt.Println("Program Version:", Version)
	// ValidationRules holds validation rules for environment variables
	var ValidationRules = map[string]func(string) bool{
		"Numeric": func(val string) bool {
			// Numeric: Allows only positive numeric values (e.g., "123", "456")
			num, err := strconv.Atoi(val)
			return err == nil && num >= 0
		},
		"Integer": func(val string) bool {
			// Integer: Allows any integer value including negative (e.g., "-1", "123")
			_, err := strconv.Atoi(val)
			return err == nil
		},
		"Floating": func(val string) bool {
			// Floating: Allows only positive floating-point values (e.g., "3.14", "0.005")
			_, err := strconv.ParseFloat(val, 64)
			if err != nil {
				return false
			}
			// Check if the value contains a decimal point
			decimalPointIndex := strings.Index(val, ".")
			if decimalPointIndex == -1 {
				return false // No decimal point found
			}
			// Check if there are digits after the decimal point
			return decimalPointIndex < len(val)-1
		},
		"TrueFalse": func(val string) bool {
			// TrueFalse: Allows values "True" or "False"
			return val == "True" || val == "False"
		},
		"String": func(val string) bool {
			// String: Allows string values with spaces (e.g., "Hello World", "This is a string")
			return true // No validation needed for string with spaces
		},
		"AlphaDash": func(val string) bool {
			// AlphaDash: Allows only alphanumeric characters and dashes (e.g., "abc123", "test-123")
			return regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(val)
		},
		// Add more validation rules as needed
	}

	// Read environment variables
	envVars := map[string]string{
		"Difficulty":                           "DIFFICULTY",
		"DayTimeSpeedRate":                     "DAY_TIME_SPEED_RATE",
		"NightTimeSpeedRate":                   "NIGHT_TIME_SPEED_RATE",
		"ExpRate":                              "EXP_RATE",
		"PalCaptureRate":                       "PAL_CAPTURE_RATE",
		"PalSpawnNumRate":                      "PAL_SPAWN_NUM_RATE",
		"PalDamageRateAttack":                  "PAL_DAMAGE_RATE_ATTACK",
		"PalDamageRateDefense":                 "PAL_DAMAGE_RATE_DEFENSE",
		"PlayerDamageRateAttack":               "PLAYER_DAMAGE_RATE_ATTACK",
		"PlayerDamageRateDefense":              "PLAYER_DAMAGE_RATE_DEFENSE",
		"PlayerStomachDecreaceRate":            "PLAYER_STOMACH_DECREACE_RATE",
		"PlayerStaminaDecreaceRate":            "PLAYER_STAMINA_DECREACE_RATE",
		"PlayerAutoHPRegeneRate":               "PLAYER_AUTO_HP_REGENE_RATE",
		"PlayerAutoHpRegeneRateInSleep":        "PLAYER_AUTO_HP_REGENE_RATE_IN_SLEEP",
		"PalStomachDecreaceRate":               "PAL_STOMACH_DECREACE_RATE",
		"PalStaminaDecreaceRate":               "PAL_STAMINA_DECREACE_RATE",
		"PalAutoHPRegeneRate":                  "PAL_AUTO_HP_REGENE_RATE",
		"PalAutoHpRegeneRateInSleep":           "PAL_AUTO_HP_REGENE_RATE_IN_SLEEP",
		"BuildObjectDamageRate":                "BUILD_OBJECT_DAMAGE_RATE",
		"BuildObjectDeteriorationDamageRate":   "BUILD_OBJECT_DETERIORATION_DAMAGE_RATE",
		"CollectionDropRate":                   "COLLECTION_DROP_RATE",
		"CollectionObjectHpRate":               "COLLECTION_OBJECT_HP_RATE",
		"CollectionObjectRespawnSpeedRate":     "COLLECTION_OBJECT_RESPAWN_SPEED_RATE",
		"EnemyDropItemRate":                    "ENEMY_DROP_ITEM_RATE",
		"DeathPenalty":                         "DEATH_PENALTY",
		"bEnablePlayerToPlayerDamage":          "ENABLE_PLAYER_TO_PLAYER_DAMAGE",
		"bEnableFriendlyFire":                  "ENABLE_FRIENDLY_FIRE",
		"bEnableInvaderEnemy":                  "ENABLE_ENEMY",
		"bActiveUNKO":                          "ACTIVE_UNKO",
		"bEnableAimAssistPad":                  "ENABLE_AIM_ASSIST_PAD",
		"bEnableAimAssistKeyboard":             "ENABLE_AIM_ASSIST_KEYBOARD",
		"DropItemMaxNum":                       "DROP_ITEM_MAX_NUM",
		"PhysicsActiveDropItemMaxNum":          "PHYSICS_ACTIVE_DROP_ITEM_MAX_NUM",
		"DropItemMaxNum_UNKO":                  "DROP_ITEM_MAX_NUM_UNKO",
		"BaseCampMaxNum":                       "BASE_CAMP_MAX_NUM",
		"BaseCampWorkerMaxNum":                 "BASE_CAMP_WORKER_MAX_NUM",
		"DropItemAliveMaxHours":                "DROP_ITEM_ALIVE_MAX_HOURS",
		"bAutoResetGuildNoOnlinePlayers":       "AUTO_RESET_GUILD_NO_ONLINE_PLAYERS",
		"AutoResetGuildTimeNoOnlinePlayers":    "AUTO_RESET_GUILD_TIME_NO_ONLINE_PLAYERS",
		"GuildPlayerMaxNum":                    "GUILD_PLAYER_MAX_NUM",
		"BaseCampMaxNumInGuild":                "BASE_CAMP_MAX_NUM_IN_GUILD",
		"PalEggDefaultHatchingTime":            "PAL_EGG_DEFAULT_HATCHING_TIME",
		"WorkSpeedRate":                        "WORK_SPEED_RATE",
		"bIsMultiplay":                         "IS_MULTIPLAY",
		"bIsPvP":                               "IS_PVP",
		"bCanPickupOtherGuildDeathPenaltyDrop": "CAN_PICKUP_OTHER_GUILD_DEATH_PENALTY_DROP",
		"bEnableNonLoginPenalty":               "ENABLE_NON_LOGIN_PENALTY",
		"bEnableFastTravel":                    "ENABLE_FAST_TRAVEL",
		"bEnableFastTravelOnlyBaseCamp":        "ENABLE_FAST_TRAVEL_ONLY_BASE_CAMP",
		"bIsStartLocationSelectByMap":          "IS_START_LOCATION_SELECT_BY_MAP",
		"bExistPlayerAfterLogout":              "EXIST_PLAYER_AFTER_LOGOUT",
		"bEnableDefenseOtherGuildPlayer":       "ENABLE_DEFENSE_OTHER_GUILD_PLAYER",
		"CoopPlayerMaxNum":                     "COOP_PLAYER_MAX_NUM",
		"ServerPlayerMaxNum":                   "MAX_PLAYERS",
		"ServerName":                           "SERVER_NAME",
		"ServerDescription":                    "SERVER_DESCRIPTION",
		"ServerPassword":                       "SERVER_PASSWORD",
		"AdminPassword":                        "ADMIN_PASSWORD",
		"bAllowClientMod":                      "ALLOW_CLIENT_MOD",
		"PublicPort":                           "SERVER_PORT",
		"RCONPort":                             "RCON_PORT",
		"RCONEnabled":                          "RCON_ENABLE",
		"bUseAuth":                             "USE_AUTH",
		"BanListURL":                           "BAN_LIST_URL",
		"Region":                               "SERVER_REGION",
		"bShowPlayerList":                      "SHOW_PLAYER_LIST",
		"RESTAPIEnabled":                       "REST_API_ENABLED",
		"RESTAPIPort":                          "REST_API_PORT",
		"bIsUseBackupSaveData":                 "USE_BACKUP_SAVE_DATA",
		"LogFormatType":                        "LOG_FORMAT_TYPE",
		"bIsShowJoinLeftMessage":               "SHOW_JOIN_LEFT_MESSAGE",
		"SupplyDropSpan":                       "SUPPLY_DROP_SPAN",
		"ChatPostLimitPerMinute":               "CHAT_POST_LIMIT",
		"bInvisibleOtherGuildBaseCampAreaFX":   "INVISIBLE_OTHER_GUILD_BASE",	
		"AutoSaveSpan":                         "AUTO_SAVE_SPAN",
		"RandomizerType":                       "RANDOMIZER_TYPE",				
		"RandomizerSeed":                       "RANDOMIZER_SEED",
		"BuildObjectHpRate":                    "BUILD_OBJECT_HP_RATE",
		"bHardcore":                            "HARDCORE",
		"bPalLost":                             "PAL_LOST",
		"bCharacterRecreateInHardcore":         "CHARACTER_RECREATE_IN_HARDCORE",
		"bBuildAreaLimit":                      "BUILD_AREA_LIMIT",
		"ItemWeightRate":                       "ITEM_WEIGHT_RATE",
		"EnablePredatorBossPal":                "ENABLE_PREDATOR_BOSS_PAL",
		"MaxBuildingLimitNum":                  "MAX_BUILDING_LIMIT_NUM",
		"ServerReplicatePawnCullDistance":      "SERVER_REPLICATE_PAWN_CULL_DISTANCE",
		"bIsRandomizerPalLevelRandom":          "IS_RANDOMIZER_PAL_LEVEL_RANDOM",
		"bAllowGlobalPalboxExport":				"ALLOW_GLOBAL_PALBOX_EXPORT",
		"bAllowGlobalPalboxImport":				"ALLOW_GLOBAL_PALBOX_IMPORT",
		"CrossplayPlatforms":					"CROSSPLAY_PLATFORMS",
		"EquipmentDurabilityDamageRate":        "EQUIPMENT_DURABILITY_DAMAGE_RATE",
		"ItemContainerForceMarkDirtyInterval":  "ITEM_CONTAINER_FORCE_MARK_DIRTY_INTERVAL",
		"PlayerDataPalStorageUpdateCheckTickInterval": "PLAYER_DATA_PAL_STORAGE_UPDATE_CHECK_TICK_INTERVAL",
		"ItemCorruptionMultiplier":             "ITEM_CORRUPTION_MULTIPLIER",
		"MonsterFarmActionSpeedRate":           "MONSTER_FARM_ACTION_SPEED_RATE",
		"DenyTechnologyList":                   "DENY_TECHNOLOGY_LIST",
		"GuildRejoinCooldownMinutes":           "GUILD_REJOIN_COOLDOWN_MINUTES",
		"AutoTransferMasterCheckIntervalSeconds": "AUTO_TRANSFER_MASTER_CHECK_INTERVAL_SECONDS",
		"AutoTransferMasterThresholdDays":      "AUTO_TRANSFER_MASTER_THRESHOLD_DAYS",
		"MaxGuildsPerFrame":                    "MAX_GUILDS_PER_FRAME",
		"BlockRespawnTime":                     "BLOCK_RESPAWN_TIME",
		"RespawnPenaltyDurationThreshold":      "RESPAWN_PENALTY_DURATION_THRESHOLD",
		"RespawnPenaltyTimeScale":              "RESPAWN_PENALTY_TIME_SCALE",
		"bDisplayPvPItemNumOnWorldMap_BaseCamp": "DISPLAY_PVP_ITEM_NUM_ON_WORLD_MAP_BASE_CAMP",
		"bDisplayPvPItemNumOnWorldMap_Player":  "DISPLAY_PVP_ITEM_NUM_ON_WORLD_MAP_PLAYER",
		"AdditionalDropItemWhenPlayerKillingInPvPMode": "ADDITIONAL_DROP_ITEM_WHEN_PLAYER_KILLING_IN_PVP_MODE",
		"AdditionalDropItemNumWhenPlayerKillingInPvPMode": "ADDITIONAL_DROP_ITEM_NUM_WHEN_PLAYER_KILLING_IN_PVP_MODE",
		"bAdditionalDropItemWhenPlayerKillingInPvPMode": "ENABLE_ADDITIONAL_DROP_ITEM_WHEN_PLAYER_KILLING_IN_PVP_MODE",
		"bEnableVoiceChat":                     "ENABLE_VOICE_CHAT",
		"VoiceChatMaxVolumeDistance":           "VOICE_CHAT_MAX_VOLUME_DISTANCE",
		"VoiceChatZeroVolumeDistance":          "VOICE_CHAT_ZERO_VOLUME_DISTANCE",
		"bAllowEnhanceStat_Health":             "ALLOW_ENHANCE_STAT_HEALTH",
		"bAllowEnhanceStat_Attack":             "ALLOW_ENHANCE_STAT_ATTACK",
		"bAllowEnhanceStat_Stamina":            "ALLOW_ENHANCE_STAT_STAMINA",
		"bAllowEnhanceStat_Weight":             "ALLOW_ENHANCE_STAT_WEIGHT",
		"bAllowEnhanceStat_WorkSpeed":          "ALLOW_ENHANCE_STAT_WORK_SPEED",
		"bEnableBuildingPlayerUIdDisplay":      "ENABLE_BUILDING_PLAYER_UID_DISPLAY",
		"BuildingNameDisplayCacheTTLSeconds":   "BUILDING_NAME_DISPLAY_CACHE_TTL_SECONDS",
		// Add other environment variables and corresponding INI keys here
	}

	// Assign value to "PublicIP" key using the function getIPAddressKey()
	envVars["PublicIP"] = getIPAddressKey()

	// Specify validation rules for each key
	envVarsValidationRules := map[string]string{
		"Difficulty":                           "String",    //Difficulty=None,
		"DayTimeSpeedRate":                     "Floating",  //DayTimeSpeedRate=1.000000,
		"NightTimeSpeedRate":                   "Floating",  //NightTimeSpeedRate=1.000000,
		"ExpRate":                              "Floating",  //ExpRate=1.000000,
		"PalCaptureRate":                       "Floating",  //PalCaptureRate=1.000000,
		"PalSpawnNumRate":                      "Floating",  //PalSpawnNumRate=1.000000,
		"PalDamageRateAttack":                  "Floating",  //PalDamageRateAttack=1.000000,
		"PalDamageRateDefense":                 "Floating",  //PalDamageRateDefense=1.000000,
		"PlayerDamageRateAttack":               "Floating",  //PlayerDamageRateAttack=1.000000,
		"PlayerDamageRateDefense":              "Floating",  //PlayerDamageRateDefense=1.000000,
		"PlayerStomachDecreaceRate":            "Floating",  //PlayerStomachDecreaceRate=1.000000,
		"PlayerStaminaDecreaceRate":            "Floating",  //PlayerStaminaDecreaceRate=1.000000,
		"PlayerAutoHPRegeneRate":               "Floating",  //PlayerAutoHPRegeneRate=1.000000,
		"PlayerAutoHpRegeneRateInSleep":        "Floating",  //PlayerAutoHpRegeneRateInSleep=1.000000,
		"PalStaminaDecreaceRate":               "Floating",  //PalStaminaDecreaceRate=1.000000,
		"PalStomachDecreaceRate":               "Floating",  //PalStomachDecreaceRate=1.000000,
		"PalAutoHPRegeneRate":                  "Floating",  //PalAutoHPRegeneRate=1.000000,
		"PalAutoHpRegeneRateInSleep":           "Floating",  //PalAutoHpRegeneRateInSleep=1.000000,
		"BuildObjectDamageRate":                "Floating",  //BuildObjectDamageRate=1.000000,
		"BuildObjectDeteriorationDamageRate":   "Floating",  //BuildObjectDeteriorationDamageRate=1.000000,
		"CollectionDropRate":                   "Floating",  //CollectionDropRate=1.000000,
		"CollectionObjectHpRate":               "Floating",  //CollectionObjectHpRate=1.000000,
		"CollectionObjectRespawnSpeedRate":     "Floating",  //CollectionObjectRespawnSpeedRate=1.000000,
		"EnemyDropItemRate":                    "Floating",  //EnemyDropItemRate=1.000000,
		"DeathPenalty":                         "String",    //DeathPenalty=All,
		"bEnablePlayerToPlayerDamage":          "TrueFalse", //bEnablePlayerToPlayerDamage=False,
		"bEnableFriendlyFire":                  "TrueFalse", //bEnableFriendlyFire=False,
		"bEnableInvaderEnemy":                  "TrueFalse", //bEnableInvaderEnemy=True,
		"bActiveUNKO":                          "TrueFalse", //bActiveUNKO=False,
		"bEnableAimAssistPad":                  "TrueFalse", //bEnableAimAssistPad=True,
		"bEnableAimAssistKeyboard":             "TrueFalse", //bEnableAimAssistKeyboard=False,
		"DropItemMaxNum":                       "Numeric",   //DropItemMaxNum=3000,
		"PhysicsActiveDropItemMaxNum":          "Integer",   //PhysicsActiveDropItemMaxNum=-1,
		"DropItemMaxNum_UNKO":                  "Numeric",   //DropItemMaxNum_UNKO=100,
		"BaseCampMaxNum":                       "Numeric",   //BaseCampMaxNum=128,
		"BaseCampWorkerMaxNum":                 "Numeric",   //BaseCampWorkerMaxNum=15,
		"DropItemAliveMaxHours":                "Floating",  //DropItemAliveMaxHours=1.000000,
		"AutoResetGuildTimeNoOnlinePlayers":    "Floating",  //AutoResetGuildTimeNoOnlinePlayers=72.000000,
		"bAutoResetGuildNoOnlinePlayers":       "TrueFalse", //bAutoResetGuildNoOnlinePlayers=False,
		"GuildPlayerMaxNum":                    "Numeric",   //GuildPlayerMaxNum=20,
		"BaseCampMaxNumInGuild":                "Numeric",   //BaseCampMaxNumInGuild=3,
		"PalEggDefaultHatchingTime":            "Floating",  //PalEggDefaultHatchingTime=72.000000,
		"WorkSpeedRate":                        "Floating",  //WorkSpeedRate=1.000000,
		"bIsMultiplay":                         "TrueFalse", //bIsMultiplay=False,
		"bIsPvP":                               "TrueFalse", //bIsPvP=False,
		"bCanPickupOtherGuildDeathPenaltyDrop": "TrueFalse", //bCanPickupOtherGuildDeathPenaltyDrop=False,
		"bEnableNonLoginPenalty":               "TrueFalse", //bEnableNonLoginPenalty=True,
		"bEnableFastTravel":                    "TrueFalse", //bEnableFastTravel=True,
		"bEnableFastTravelOnlyBaseCamp":        "TrueFalse", //bEnableFastTravelOnlyBaseCamp=False,
		"bIsStartLocationSelectByMap":          "TrueFalse", //bIsStartLocationSelectByMap=True,
		"bExistPlayerAfterLogout":              "TrueFalse", //bExistPlayerAfterLogout=False,
		"bEnableDefenseOtherGuildPlayer":       "TrueFalse", //bEnableDefenseOtherGuildPlayer=False,
		"CoopPlayerMaxNum":                     "Numeric",   //CoopPlayerMaxNum=4,
		"ServerPlayerMaxNum":                   "Numeric",   //ServerPlayerMaxNum=32,
		"ServerName":                           "String",    //ServerName="Default Palworld Server",
		"ServerDescription":                    "String",    //ServerDescription="",
		"ServerPassword":                       "AlphaDash", //ServerPassword="",
		"AdminPassword":                        "AlphaDash", //AdminPassword="",
		"bAllowClientMod":                      "TrueFalse", //bAllowClientMod=True,
		"PublicIP":                             "String",    //PublicIP="",
		"PublicPort":                           "Numeric",   //PublicPort=8211,
		"RCONPort":                             "Numeric",   //RCONPort=25575,
		"RCONEnabled":                          "TrueFalse", //RCONEnabled=False,
		"bUseAuth":                             "TrueFalse", //bUseAuth=True,
		"BanListURL":                           "String",    //BanListURL="https://api.palworldgame.com/api/banlist.txt"
		"Region":                               "String",    //Region="",
		"bShowPlayerList":                      "TrueFalse", //bShowPlayerList=False
		"RESTAPIEnabled":                       "TrueFalse", //RESTAPIEnabled=False
		"RESTAPIPort":                          "Numeric",   //RESTAPIPort=8212
		"bIsUseBackupSaveData":                 "TrueFalse", //bIsUseBackupSaveData=True
		"LogFormatType":                        "String",    //LogFormatType=Text
		"bIsShowJoinLeftMessage":               "TrueFalse", //bIsShowJoinLeftMessage=True,
		"SupplyDropSpan":                       "Numeric",   //SupplyDropSpan=180
		"ChatPostLimitPerMinute":               "Numeric",   //ChatPostLimitPerMinute=10	
		"bInvisibleOtherGuildBaseCampAreaFX":   "TrueFalse", //bInvisibleOtherGuildBaseCampAreaFX=False,		
		"AutoSaveSpan":                         "Numeric",   //AutoSaveSpan=30,		
		"RandomizerType":                       "String",    //RandomizerType=Node,		
		"RandomizerSeed":                       "String",    //RandomizerSeed="",
		"BuildObjectHpRate":                    "Floating",  //BuildObjectHpRate=1.000000,
		"bHardcore":                         	"TrueFalse", //bHardcore=False,
		"bPalLost":                         	"TrueFalse", //bPalLost=False,
		"bCharacterRecreateInHardcore":         "TrueFalse", //bCharacterRecreateInHardcore=False,
		"bBuildAreaLimit":                      "TrueFalse", //bBuildAreaLimit=False,
		"ItemWeightRate":                       "Floating",  //ItemWeightRate=1.000000,
		"EnablePredatorBossPal":                "TrueFalse", //EnablePredatorBossPal=True,
		"MaxBuildingLimitNum":                  "Numeric",   //MaxBuildingLimitNum=0,
		"ServerReplicatePawnCullDistance":      "Floating",  //ServerReplicatePawnCullDistance=15000.000000,
		"bIsRandomizerPalLevelRandom":          "TrueFalse", //bIsRandomizerPalLevelRandom=False,
		"bAllowGlobalPalboxExport":				"TrueFalse", //bAllowGlobalPalboxExport=True,
		"bAllowGlobalPalboxImport":				"TrueFalse", //bAllowGlobalPalboxImport=False,		
		"CrossplayPlatforms":					"String",	 //CrossplayPlatforms=(Steam,Xbox,PS5,Mac),
		"EquipmentDurabilityDamageRate":        "Floating",  //EquipmentDurabilityDamageRate=1.000000,
		"ItemContainerForceMarkDirtyInterval":  "Floating",  //ItemContainerForceMarkDirtyInterval=1.000000,
		"PlayerDataPalStorageUpdateCheckTickInterval": "Floating", //PlayerDataPalStorageUpdateCheckTickInterval=1.000000,
		"ItemCorruptionMultiplier":             "Floating",  //ItemCorruptionMultiplier=1.000000,
		"MonsterFarmActionSpeedRate":           "Floating",  //MonsterFarmActionSpeedRate=1.000000,
		"DenyTechnologyList":                   "String",    //DenyTechnologyList=,
		"GuildRejoinCooldownMinutes":           "Numeric",   //GuildRejoinCooldownMinutes=0,
		"AutoTransferMasterCheckIntervalSeconds": "Floating", //AutoTransferMasterCheckIntervalSeconds=3600.000000,
		"AutoTransferMasterThresholdDays":      "Numeric",   //AutoTransferMasterThresholdDays=14,
		"MaxGuildsPerFrame":                    "Numeric",   //MaxGuildsPerFrame=10,
		"BlockRespawnTime":                     "Floating",  //BlockRespawnTime=5.000000,
		"RespawnPenaltyDurationThreshold":      "Floating",  //RespawnPenaltyDurationThreshold=0.000000,
		"RespawnPenaltyTimeScale":              "Floating",  //RespawnPenaltyTimeScale=2.000000,
		"bDisplayPvPItemNumOnWorldMap_BaseCamp": "TrueFalse", //bDisplayPvPItemNumOnWorldMap_BaseCamp=False,
		"bDisplayPvPItemNumOnWorldMap_Player":  "TrueFalse", //bDisplayPvPItemNumOnWorldMap_Player=False,
		"AdditionalDropItemWhenPlayerKillingInPvPMode": "String", //AdditionalDropItemWhenPlayerKillingInPvPMode="PlayerDropItem",
		"AdditionalDropItemNumWhenPlayerKillingInPvPMode": "Numeric", //AdditionalDropItemNumWhenPlayerKillingInPvPMode=1,
		"bAdditionalDropItemWhenPlayerKillingInPvPMode": "TrueFalse", //bAdditionalDropItemWhenPlayerKillingInPvPMode=False,
		"bEnableVoiceChat":                     "TrueFalse", //bEnableVoiceChat=False,
		"VoiceChatMaxVolumeDistance":           "Floating",  //VoiceChatMaxVolumeDistance=3000.000000,
		"VoiceChatZeroVolumeDistance":          "Floating",  //VoiceChatZeroVolumeDistance=15000.000000,
		"bAllowEnhanceStat_Health":             "TrueFalse", //bAllowEnhanceStat_Health=True,
		"bAllowEnhanceStat_Attack":             "TrueFalse", //bAllowEnhanceStat_Attack=True,
		"bAllowEnhanceStat_Stamina":            "TrueFalse", //bAllowEnhanceStat_Stamina=True,
		"bAllowEnhanceStat_Weight":             "TrueFalse", //bAllowEnhanceStat_Weight=True,
		"bAllowEnhanceStat_WorkSpeed":          "TrueFalse", //bAllowEnhanceStat_WorkSpeed=True,
		"bEnableBuildingPlayerUIdDisplay":      "TrueFalse", //bEnableBuildingPlayerUIdDisplay=False,
		"BuildingNameDisplayCacheTTLSeconds":   "Numeric",   //BuildingNameDisplayCacheTTLSeconds=60,
		// Add other keys as needed
	}

	// Specify keys for which quotes should be added
	envVarsQuotes := map[string]bool{
		"ServerName":        true,
		"ServerPassword":    true,
		"AdminPassword":     true,
		"ServerDescription": true,
		"BanListURL":        true,
		"PublicIP":          true,
		"AdditionalDropItemWhenPlayerKillingInPvPMode": true,
		// Add other keys as needed
	}
	// Determine the operating system
	var osFolder string
	switch runtime.GOOS {
	case "windows":
		osFolder = "WindowsServer"
	case "linux":
		// Check if the WINEPREFIX environment variable exists
		if _, winePrefixExists := os.LookupEnv("WINEPREFIX"); winePrefixExists {
			osFolder = "WindowsServer"
		} else if _, err := exec.LookPath("proton"); err == nil {
			osFolder = "WindowsServer"
		} else {
			osFolder = "LinuxServer"
		}
	default:
		fmt.Println("Unsupported operating system")
		return
	}

	// Get the absolute path to the INI file
	iniFilePath, err := filepath.Abs(fmt.Sprintf("Pal/Saved/Config/%s/PalWorldSettings.ini", osFolder))
	if err != nil {
		fmt.Printf("Error getting absolute path: %v\n", err)
		return
	}

	// Check if PalWorldSettings.ini exists
	fileInfo, err := os.Stat(iniFilePath)
	if os.IsNotExist(err) {
		// PalWorldSettings.ini does not exist
		// Check if DefaultPalWorldSettings.ini exists in the current directory
		defaultIniPath := "DefaultPalWorldSettings.ini"
		if _, err := os.Stat(defaultIniPath); !os.IsNotExist(err) {
			// DefaultPalWorldSettings.ini exists, so move it to the desired location
			newIniPath := fmt.Sprintf("Pal/Saved/Config/%s/PalWorldSettings.ini", osFolder)
			err := copyFile(defaultIniPath, iniFilePath)
			if err != nil {
				fmt.Printf("Error copying file: %v\n", err)
				return
			}
			fmt.Println("DefaultPalWorldSettings.ini copied to:", newIniPath)
		} else {
			fmt.Println("PalWorldSettings.ini not found and DefaultPalWorldSettings.ini does not exist in the current directory.")
			return // No need to continue if PalWorldSettings.ini doesn't exist and DefaultPalWorldSettings.ini isn't found
		}
	} else if fileInfo.Size() == 0 || fileInfo.Size() < 1200 {
		// PalWorldSettings.ini exists but is empty
		// Copy the default INI file
		defaultIniPath := "DefaultPalWorldSettings.ini"
		newIniPath := fmt.Sprintf("Pal/Saved/Config/%s/PalWorldSettings.ini", osFolder)
		err := copyFile(defaultIniPath, iniFilePath)
		if err != nil {
			fmt.Printf("Error copying file: %v\n", err)
			return
		}
		fmt.Println("DefaultPalWorldSettings.ini copied to:", newIniPath)
	} else {
		fmt.Println("PalWorldSettings.ini found at:", iniFilePath)
	}

	// Read the contents of the original INI file
	iniOpenFIle, err := os.Open(iniFilePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer iniOpenFIle.Close()

	iniContent, err := io.ReadAll(iniOpenFIle)
	if err != nil {
		fmt.Printf("Error reading INI file: %v\n", err)
		return
	}

	// Update values based on environment variables
	for key, value := range envVars {

		//val is the value that is in the enviroment variable, ok is true or false based of it exitis
		//LookupEnv retrieves the value of the environment variable named by the key. If the variable is present in the environment the value (which may be empty) is returned and the boolean is true. Otherwise the returned value will be empty and the boolean will be false.
		val, ok := os.LookupEnv(value)

		// If the environment variable doesn't exist skip
		if !ok {
			continue
		}

		//The variable exitis but is empty, so it will fail the validation so just set it to empty
		if ok && val == "" {
			fmt.Printf("Updating empty key: %s\n", key)
			setINIValue(&iniContent, key, "", envVarsQuotes[key])
		}

		//The Variable is set and it is not empty so validate and if true then set it in the file
		if ok && val != "" {
			// Check if there's a validation rule for the key
			if ruleName, ok := envVarsValidationRules[key]; ok {
				// Check if there's a validation function for the rule name
				if rule, ok := ValidationRules[ruleName]; ok {
					// Validate the value based on the rule
					if !rule(val) {
						fmt.Printf("Validation failed for key: %s, value: %s\n", key, val)
						continue
					}
				} else {
					fmt.Printf("No validation rule found for key: %s\n", key)
				}
			} else {
				fmt.Printf("No validation rule specified for key: %s\n", key)
			}

			// Update the value in the INI file
			fmt.Printf("Updating key: %s with value: %s\n", key, val)
			setINIValue(&iniContent, key, val, envVarsQuotes[key])

		}
	}

	// Write the updated contents back to the INI file
	err = os.WriteFile(iniFilePath, iniContent, 0644)
	if err != nil {
		fmt.Printf("Error writing updated INI file: %v\n", err)
		return
	}

	fmt.Println("INI file updated successfully.")
}

// setINIValue updates the value for the specified key in the INI content.
func setINIValue(content *[]byte, key, value string, addQuotes bool) {
	// Convert content to string for easy manipulation
	contentStr := string(*content)

	// Create the search string for the key
	searchStr := fmt.Sprintf("%s=", key)

	// Find the position of the key in the content
	pos := strings.Index(contentStr, searchStr)
	if pos == -1 {
		// Key not found
		fmt.Printf("Key not found: %s\n", key)
		return
	}

	// If addQuotes is true and the key requires quotes, add quotes around the value
	if addQuotes {
		value = fmt.Sprintf(`"%s"`, value)
	}

	// Replace from after '=' up to (not including) the next real field delimiter.
	start := pos + len(searchStr)
	end := valueEndIndex(contentStr, start)
	if end > len(*content) {
		end = len(*content)
	}

	// Update the content slice in place
	*content = append((*content)[:start], append([]byte(value), (*content)[end:]...)...)
}

// valueEndIndex returns the index of the delimiter that ends the OptionSettings
// value starting at start (the byte after '='). The delimiter itself (',' or the
// closing ')' of OptionSettings) is not included.
//
// Palworld values are comma-separated inside OptionSettings=(...), but quoted
// strings and tuples may contain ',' or ')' that are not field boundaries.
// A comma ends the value only when it is outside quotes and is followed by a
// key assignment (Identifier=). A ')' ends the value only when it is outside
// quotes, is not closing a nested tuple, and no later Identifier= field exists
// (true end of OptionSettings). Leftover junk from older truncated writes is
// therefore included in the replaced span so the next run can repair it.
func valueEndIndex(s string, start int) int {
	inQuotes := false
	depth := 0
	for i := start; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			if !inQuotes {
				inQuotes = true
				continue
			}
			// Closing quote of a quoted value. Leftover junk from older
			// truncated writes may follow (unmatched quotes and parens);
			// skip it so the next real field boundary is the delimiter.
			return quotedValueDelimiter(s, i+1)
		}
		if inQuotes {
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
				continue
			}
			// Looks like the OptionSettings closer. If another field still
			// follows, this ')' is leftover corruption — keep scanning.
			if hasLaterFieldBoundary(s, i+1) {
				continue
			}
			return i
		case ',':
			if depth == 0 && isFieldKeyEquals(s, i+1) {
				return i
			}
		}
	}
	return len(s)
}

// quotedValueDelimiter returns the delimiter after a quoted OptionSettings
// value. The next ",Identifier=" is preferred so leftover corruption between
// this value and the next key is included in the replaced span. If this is
// the last field, the last ')' is the OptionSettings closer.
func quotedValueDelimiter(s string, i int) int {
	for j := i; j < len(s); j++ {
		if s[j] == ',' && isFieldKeyEquals(s, j+1) {
			return j
		}
	}
	last := -1
	for j := i; j < len(s); j++ {
		if s[j] == ')' {
			last = j
		}
	}
	if last >= 0 {
		return last
	}
	return len(s)
}

func isIdentStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// isFieldKeyEquals reports whether s[i:] starts with Identifier=.
func isFieldKeyEquals(s string, i int) bool {
	if i >= len(s) || !isIdentStart(s[i]) {
		return false
	}
	i++
	for i < len(s) && isIdentCont(s[i]) {
		i++
	}
	return i < len(s) && s[i] == '='
}

// hasLaterFieldBoundary reports whether a real ",Identifier=" field appears at
// or after start. Quote tracking is intentionally skipped: leftover junk from
// truncated writes often has unmatched quotes that would hide the next key.
func hasLaterFieldBoundary(s string, start int) bool {
	for i := start; i < len(s); i++ {
		if s[i] == ',' && isFieldKeyEquals(s, i+1) {
			return true
		}
	}
	return false
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	srcOpenFile, err := os.Open(src)

	if err != nil {
		return err
	}
	defer srcOpenFile.Close()

	data, err := io.ReadAll(srcOpenFile)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func getIPAddressKey() string {
	// Check if PUBLIC_IP environment variable exists and is not empty
	val, ok := os.LookupEnv("PUBLIC_IP")
	if ok && val != "" {
		return "PUBLIC_IP"
	}

	// Fallback to SERVER_IP if PUBLIC_IP is empty or does not exist
	return "SERVER_IP"
}
